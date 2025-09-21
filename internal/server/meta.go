package server

import "regexp"

func extractMeta(html string) (title, description, keywords string) {
	titleRe := regexp.MustCompile(`(?i)<title>(.*?)</title>`)
	descRe := regexp.MustCompile(`(?i)<meta\s+name=["']description["']\s+content=["'](.*?)["']`)
	keyRe := regexp.MustCompile(`(?i)<meta\s+name=["']keywords["']\s+content=["'](.*?)["']`)

	titleMatch := titleRe.FindStringSubmatch(html)
	if len(titleMatch) > 1 {
		title = titleMatch[1]
	}

	descMatch := descRe.FindStringSubmatch(html)
	if len(descMatch) > 1 {
		description = descMatch[1]
	}

	keyMatch := keyRe.FindStringSubmatch(html)
	if len(keyMatch) > 1 {
		keywords = keyMatch[1]
	}

	return
}
