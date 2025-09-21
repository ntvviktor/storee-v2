package utils

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"gopkg.in/yaml.v3"
)

func RandomString(n int) string {
	var seededRand = rand.New(rand.NewSource(time.Now().UnixNano()))
	var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	s := make([]rune, n)
	for i := range s {
		s[i] = letters[seededRand.Intn(len(letters))]
	}
	return string(s)
}

func ToKebabCase(input string) string {
	words := strings.Fields(input)
	kebabCase := strings.Join(words, "-")
	kebabCase = strings.ToLower(kebabCase)
	return kebabCase
}

func UppercaseFirstChar(str string) string {
	for i, v := range str {
		return string(unicode.ToUpper(v)) + str[i+1:]
	}
	return ""
}

func LowercaseFirstChar(str string) string {
	return strings.ToLower(str)
}

func MapToString(m map[string]string) string {
	b := ""
	for key, value := range m {
		if len(b) != 0 {
			b += "; "
		}
		b += fmt.Sprintf("%s: %s", key, value)
	}
	b += "."
	return b
}

func StringToInt64(str string) (int64, error) {
	i, err := strconv.ParseInt(str, 10, 64)
	if err != nil {
		return 0, err
	}
	return i, nil
}

func StringToInt(str string) (int, error) {
	i, err := strconv.Atoi(str)
	if err != nil {
		return 0, err
	}
	return i, nil
}

func CapitalizeString(str string) string {
	words := strings.FieldsFunc(str, func(r rune) bool {
		// Split the string on underscores or hyphens
		return r == '_' || r == '-'
	})

	// Capitalize the first letter of each word
	for i, word := range words {
		words[i] = cases.Title(language.Und, cases.NoLower).String(word)
	}

	// Join the words back into a string
	result := strings.Join(words, " ")

	return result
}

func MarshallFastJson(o any) string {
	val, _ := json.Marshal(o)
	return string(val)
}

func UnmarshalFastJson(data []byte, o any) {
	json.Unmarshal(data, o)
}

func MarshallFastYaml(o any) string {
	val, _ := yaml.Marshal(o)
	return string(val)
}

func UnmarshalFastYaml(data []byte, o any) {
	yaml.Unmarshal(data, o)
}

func AddTrailingSlashIfNeeded(s string) string {
	s = RemoveTrailingSlashIfAny(s)
	return s + "/"
}

func RemoveTrailingSlashIfAny(s string) string {
	if len(s) > 0 {
		if s[len(s)-1] == '/' {
			return s[:len(s)-1]
		}
	}
	return s
}

func TruncateString(s string, maxLen int) string {
	if maxLen > len(s) {
		return s
	}
	return s[:maxLen]
}

func removeAccents(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	output, _, _ := transform.String(t, s)
	return output
}

func Slugify(s string) string {
	// Replace non-ASCII characters with their closest ASCII approximation
	s = strings.ToLower(s)
	s = strings.TrimSpace(s)
	s = removeAccents(s)
	s = strings.Join(strings.Fields(s), "-")
	reg := regexp.MustCompile(`[^a-z0-9-]+`)
	s = reg.ReplaceAllString(s, "")
	return s
}

func IsValidID(id string) bool {
	// Define a regular expression pattern to match the expected ID format
	pattern := `^[\w-]+$`
	matched, err := regexp.MatchString(pattern, id)
	if err != nil {
		return false
	}
	return matched
}

func HashStringToUInt64(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}
