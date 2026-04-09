package urlshortener

import (
	"crypto/md5"
	"errors"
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

func encode(url string) string {
	hash := md5.Sum([]byte(url))
	n := int(hash[0])<<24 | int(hash[1])<<16 | int(hash[2])<<8 | int(hash[3])
	if n < 0 {
		n = -n
	}
	base := len(alphabet)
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
	code := encode(url)
	s.urlToCode[url] = code
	s.codeToURL[code] = url
	return code, nil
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
