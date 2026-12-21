package util

import "fmt"

const (
	DefaultChromeVersion  = 159
	DefaultFirefoxVersion = 162
	DefaultEdgeVersion    = 159
	DefaultSafariVersion  = "27.3"

	UserAgentHeader = "User-Agent"
)

func ChromeUserAgent(version int64) string {
	return fmt.Sprintf("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%d.0.0.0 Safari/537.36", version)
}

func FirefoxUserAgent(version int64) string {
	return fmt.Sprintf("Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:%d.0) Gecko/20100101 Firefox/%d.0", version, version)
}

func EdgeUserAgent(version int64) string {
	return fmt.Sprintf("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%d.0.0.0 Safari/537.36 Edg/%d.0.0.0", version, version)
}

func SafariUserAgent(version string) string {
	return fmt.Sprintf("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/%s Safari/605.1.15", version)
}

func DefaultChromeUserAgent() string {
	return ChromeUserAgent(DefaultChromeVersion)
}

func DefaultFirefoxUserAgent() string {
	return FirefoxUserAgent(DefaultFirefoxVersion)
}

func DefaultEdgeUserAgent() string {
	return EdgeUserAgent(DefaultEdgeVersion)
}

func DefaultSafariUserAgent() string {
	return SafariUserAgent(DefaultSafariVersion)
}
