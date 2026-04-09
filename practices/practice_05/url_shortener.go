package urlshortener

import (
	"crypto/md5"
	"errors"
	"fmt"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const codeLen = 6

type URLShortener struct {
	urlToCode map[string]string
	codeToURL map[string]string
}

func NewURLShortener() *URLShortener {
	return &URLShortener{
		urlToCode: make(map[string]string),
		codeToURL: make(map[string]string),
	}
}

func encode(url string, salt int) string {
	hash := md5.Sum([]byte(fmt.Sprintf("%s:%d", url, salt)))
	n := uint32(hash[0])<<24 | uint32(hash[1])<<16 | uint32(hash[2])<<8 | uint32(hash[3])
	base := uint32(len(alphabet))
	code := make([]byte, codeLen)
	for i := codeLen - 1; i >= 0; i-- {
		code[i] = alphabet[n%base]
		n /= base
	}
	return string(code)
}

func (s *URLShortener) Shorten(url string) (string, error) {
	if url == "" {
		return "", errors.New("url is empty")
	}
	if code, ok := s.urlToCode[url]; ok {
		return code, nil
	}
	for salt := 0; ; salt++ {
		code := encode(url, salt)
		if existing, taken := s.codeToURL[code]; !taken || existing == url {
			s.urlToCode[url] = code
			s.codeToURL[code] = url
			return code, nil
		}
	}
}

func (s *URLShortener) Resolve(code string) (string, error) {
	url, ok := s.codeToURL[code]
	if !ok {
		return "", errors.New("code not found")
	}
	return url, nil
}

func (s *URLShortener) Delete(code string) error {
	url, ok := s.codeToURL[code]
	if !ok {
		return errors.New("code not found")
	}
	delete(s.codeToURL, code)
	delete(s.urlToCode, url)
	return nil
}
