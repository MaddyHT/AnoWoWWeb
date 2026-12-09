package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"
)

// Константы из TrinityCore (src/common/Cryptography/Authentication/SRP6.cpp):
// v1 — 1024-битная группа, v2 — 2048-битная группа RFC 5054. g = 2 в обоих.
var (
	srpN1 = mustHex("86A7F6DEEB306CE519770FE37D556F29944132554DED0BD68205E27F3231FEF5A1" +
		"0108238A3150C59CAF7B0B6478691C13A6ACF5E1B5ADAFD4A943D4A21A142B800E8A" +
		"55F8BFBAC700EB77A7235EE5A609E350EA9FC19F10D921C2FA832E4461B7125D38D2" +
		"54A0BE873DFC27858ACB3F8B9F258461E4373BC3A6C2A9634324AB")
	srpN2 = mustHex("AC6BDB41324A9A9BF166DE5E1389582FAF72B6651987EE07FC3192943DB56050A37329CBB4A099ED8193E0757767A13DD52312AB4B03310DCD7F48A9DA04FD50E8083969EDB767B0CF6095179A163AB3661A05FBD5FAAAE82918A9962F0B93B855F97993EC975EEAA80D740ADBF4FF747359D041D5C33EA71D281E446B14773BCA97B43A23FB801676BD207A436C6481F1D2B9078717461A5B9D32E688F87748544523B524B0D57D5EA77A2775D2ECFA032CFBDBF52FB3786160279004E57AE6AF874E7303CE53299CCC041C7BC308D82A5698F3A8D0C38271AE35F8E9DBFBB694B5C803D89F7AE435DE236D525F54759B65E372FCD68EF20FA7111F9E4AFF73")
)

func mustHex(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 16)
	if !ok {
		panic("битая SRP-константа")
	}
	return n
}

// toLE — число как fixed-size little-endian байтовый массив
// (аналог TrinityCore BigNumber::ToByteArray<>).
func toLE(v *big.Int, size int) []byte {
	src := v.Bytes() // big-endian
	out := make([]byte, size)
	for i, b := range src {
		out[len(src)-1-i] = b
	}
	return out
}

// pbkdf2SHA512 — минимальная реализация PBKDF2 (RFC 2898), без зависимостей.
func pbkdf2SHA512(password, salt []byte, iter, keyLen int) []byte {
	hashLen := sha512.Size
	blocks := (keyLen + hashLen - 1) / hashLen
	out := make([]byte, 0, blocks*hashLen)
	for block := 1; block <= blocks; block++ {
		msg := make([]byte, 0, len(salt)+4)
		msg = append(msg, salt...)
		var idx [4]byte
		binary.BigEndian.PutUint32(idx[:], uint32(block))
		msg = append(msg, idx[:]...)
		u := macSHA512(password, msg)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iter; i++ {
			u = macSHA512(password, u)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

func macSHA512(key, msg []byte) []byte {
	h := hmac.New(sha512.New, key)
	h.Write(msg)
	return h.Sum(nil)
}

// verifierSRP6v2 — Battle.net SRP6 v2 (современное ядро, srp_version = 2).
// x = PBKDF2-HMAC-SHA512("UPPERHEX(SHA256(UPPER(email))):password", salt, 15000)
// с исправлением знакового бита, как в BnetSRP6v2Base::CalculateX.
func verifierSRP6v2(email, password string, salt []byte) []byte {
	emailHash := sha256.Sum256([]byte(strings.ToUpper(email)))
	srpPassword := fmt.Sprintf("%X:%s", emailHash, password)
	xBytes := pbkdf2SHA512([]byte(srpPassword), salt, 15000, 64)

	x := new(big.Int).SetBytes(xBytes)
	if xBytes[0]&0x80 != 0 { // фикс знакового бита из TrinityCore
		x.Sub(x, new(big.Int).Lsh(big.NewInt(1), 512))
	}
	x.Mod(x, new(big.Int).Sub(srpN2, big.NewInt(1)))

	v := new(big.Int).Exp(big.NewInt(2), x, srpN2)
	return toLE(v, 256)
}

// verifierSRP6v1 — Battle.net SRP6 v1 (старые аккаунты, srp_version = 1).
// x = SHA256(salt || SHA256(UPPER(email:password))), без PBKDF2.
func verifierSRP6v1(email, password string, salt []byte) []byte {
	creds := strings.ToUpper(email + ":" + password)
	h1 := sha256.Sum256([]byte(creds))
	buf := make([]byte, 0, len(salt)+sha256.Size)
	buf = append(buf, salt...)
	buf = append(buf, h1[:]...)
	h2 := sha256.Sum256(buf)

	x := new(big.Int).SetBytes(h2[:])
	v := new(big.Int).Exp(big.NewInt(2), x, srpN1)
	return toLE(v, 256)
}

// verifySRP6 — сверяет пароль с salt/verifier из таблицы account.
func verifySRP6(email, password string, srpVersion int, salt, verifier []byte) bool {
	var calc []byte
	switch srpVersion {
	case 1:
		calc = verifierSRP6v1(email, password, salt)
	case 2:
		calc = verifierSRP6v2(email, password, salt)
	default:
		return false
	}
	// Нормализуем: ядро хранит верификатор как 256 байт little-endian.
	stored := make([]byte, 256)
	copy(stored, verifier)
	return hmac.Equal(calc, stored) // сравнение в постоянном времени
}
