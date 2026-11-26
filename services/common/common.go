package common

import (
	"os"
	"strings"
	"sync"

	"qvault/utils"

	"github.com/qmaru/minitools/v2/hashx/blake3"
)

var GetMasterKey = sync.OnceValues(func() ([]byte, error) {
	return utils.ValidateMasterKey(os.Getenv("MASTER_KEY"))
})

func HashAPIKey(apiKey string) (string, error) {
	hash := blake3.New()
	if _, err := hash.Write([]byte(apiKey)); err != nil {
		return "", err
	}
	return hash.SumStream().ToHex(), nil
}

func DotenvKey(key string) string {
	key = strings.ReplaceAll(key, ".", "_")
	return strings.ReplaceAll(key, "-", "_")
}

func EscapeDotenvValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	value = strings.ReplaceAll(value, "\r", `\r`)
	return strings.ReplaceAll(value, "\n", `\n`)
}
