package server

import (
	"regexp"
	"strings"
)

func getPopupHTML() string {
	return `
	<!-- Button which triggers modal -->
	<button type="button" data-popup-target="example" style="display:none;">Default popup</button>
	<!-- Popup -->
	<div class="popup" data-popup-id="example" tabindex="-1" role="dialog">
		<div class="popup__container">
			<div class="popup__close"><span></span><span></span></div>
			<div class="popup__content">
				<div class="popup__title"></div>
				<div class="popup__body"></div>
			</div>
		</div>
	</div>`
}

// processHTML applies all regex replacements
func applyTransform(html string, alias string) string {
	// Remove newlines
	re := regexp.MustCompile(`(\r\n|\n|\r)`)
	html = re.ReplaceAllString(html, ` `)

	// Example popup injection
	re = regexp.MustCompile(`</body>`)

	// inject popup
	html = re.ReplaceAllString(html, getPopupHTML()+"</body>")

	// Data attributes
	// For img links
	re = regexp.MustCompile(`href="([^>]+).(jpg|gif|png)`)
	html = re.ReplaceAllString(html, `href="javascript: void(0)" class="getcontent" data-action="getimage" data-alias="$1.$2"`)

	// For text links
	re = regexp.MustCompile(`href="([^>]+).(txt)`)
	html = re.ReplaceAllString(html, `href="javascript: void(0)" class="getcontent" data-action="gettext" data-alias="$1.$2"`)

	// For html files in /info
	re = regexp.MustCompile(`href="info\/([^>]+).(htm|html)`)
	html = re.ReplaceAllString(html, `href="javascript: void(0)" class="getcontent" data-action="getiframe" data-alias="info/$1.$2"`)

	// Font to span replacements
	re = regexp.MustCompile(`<font[^>]+>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-gray">$1</span>`)

	// Icons
	// Icons
	// Add Zip icon
	re = regexp.MustCompile(`<font([^>]+)>([^>]+) (ZIP|RPM|BIN|EXE|RAR|TGZ|GZ|SIT|SEA|TAR)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="link">$2 $3<svg style="height:16px" xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="feather feather-download"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="7 10 12 15 17 10"></polyline><line x1="12" y1="15" x2="12" y2="3"></line></svg></span>`)

	// Text icon
	re = regexp.MustCompile(`<img([^>]+)src="info.jpg"([^>]+)>`)
	html = re.ReplaceAllString(html, `<span class="button color-blue"><svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="feather feather-file-text"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="16" y1="13" x2="8" y2="13"></line><line x1="16" y1="17" x2="8" y2="17"></line><polyline points="10 9 9 9 8 9"></polyline></svg></span>`)

	// Long read icon
	re = regexp.MustCompile(`<img([^>]+)src="info2.gif"([^>]+)>`)
	html = re.ReplaceAllString(html, `<span class="button color-gray"><svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="feather feather-book"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"></path><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"></path></svg></span>`)

	// Thumb
	re = regexp.MustCompile(`<img([^>]+)src="img\/img.jpg"([^>]+)>`)
	html = re.ReplaceAllString(html, `<span class="button color-gray"><svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="feather feather-image"><rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect><circle cx="8.5" cy="8.5" r="1.5"></circle><polyline points="21 15 16 10 5 21"></polyline></svg></span>`)

	// Star icon
	re = regexp.MustCompile(`<img([^>]+)src="img\/star.gif"([^>]+)>`)
	html = re.ReplaceAllString(html, `<svg style="color:#ffffff;" xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="feather feather-star"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"></polygon></svg>`)

	// Faq icon
	re = regexp.MustCompile(`<img([^>]+)src="faq.gif"([^>]+)>`)
	html = re.ReplaceAllString(html, `<span class="button color-gray"><svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="feather feather-help-circle"><circle cx="12" cy="12" r="10"></circle><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"></path><line x1="12" y1="17" x2="12" y2="17"></line></svg></span>`)

	// No icon
	re = regexp.MustCompile(`<img([^>]+)src="img\/chk-none.jpg"([^>]+)>`)
	html = re.ReplaceAllString(html, `<svg style="color:#F44336;" xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="feather feather-x"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>`)

	// Yes icon
	re = regexp.MustCompile(`<img([^>]+)src="img\/check-grn.jpg"([^>]+)>`)
	html = re.ReplaceAllString(html, `<svg style="color:#7cb342;" xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="feather feather-check"><polyline points="20 6 9 17 4 12"></polyline></svg>`)

	// Diskette icon
	re = regexp.MustCompile(`<img([^>]+)src="img\/disk.gif"([^>]+)>`)
	html = re.ReplaceAllString(html, `Drivers`)

	re = regexp.MustCompile(`<font([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-gray">$2</span>`)

	// Text styles
	/*
	   grey
	   #FFFFFF white
	   #C0C0C0 grey
	   #40A4C0 light blue
	   #FF8080 pink
	   #40A4C0 teal
	   #60C0FF bright blue
	   #0080FF purple-blue
	   #80FFFF bright teal
	*/

	re = regexp.MustCompile(`<font([^>]+)color="#FFFFFF"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-white">$3</span>`)

	re = regexp.MustCompile(`/<font([^>]+)color="#C0C0C0"([^>]+)>(.*?)<\/font>/g`)
	html = re.ReplaceAllString(html, `<span class="text-gray">$3</span>`)

	re = regexp.MustCompile(`<font([^>]+)color="#DCDCDC"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-gray">$3</span>`)

	re = regexp.MustCompile(`<font([^>]+)color="#40A4C0"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-blue">$3</span>`)

	re = regexp.MustCompile(`<font([^>]+)color="#0000FF"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-blue">$3</span>`)

	re = regexp.MustCompile(`<font([^>]+)color="#FF8080"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-pink">$3</span>`)

	re = regexp.MustCompile(`<font([^>]+)color="#60C0FF"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-light-blue">$3</span>`)

	re = regexp.MustCompile(`<font([^>]+)color="#0080FF"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-violet-blue">$3</span>`)

	re = regexp.MustCompile(`<font([^>]+)color="#FF0000"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-red">$3</span>`)

	re = regexp.MustCompile(`<font([^>]+)size="2"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-gray">$3</span>`)

	re = regexp.MustCompile(`<font([^>]+)face="Arial"([^>]+)>(.*?)<\/font>`)
	html = re.ReplaceAllString(html, `<span class="text-gray">$3</span>`)

	// Fixes

	// Replace gif thumb of Earth to jpeg thumb
	re = regexp.MustCompile(`/src="img\/forum.gif"`)
	html = re.ReplaceAllString(html, `src="img/forum.jpg"`)

	// Remove html breaklines
	re = regexp.MustCompile(`<p align="center">&nbsp;</p>`)
	html = re.ReplaceAllString(html, ``)

	// Only match relative .htm/.html links, not starting with http or mailto
	re = regexp.MustCompile(`href="([^"]+?)\.(htm|html)"`)
	html = re.ReplaceAllStringFunc(html, func(m string) string {
		matches := re.FindStringSubmatch(m)
		if len(matches) < 3 {
			return m
		}
		link := matches[1]

		if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") || strings.HasPrefix(link, "mailto:") {
			return m
		}
		return `href="/` + link + `"`
	})

	// Normalize download links: legacy HTML uses Windows backslashes (downloads\file.zip).
	// Browsers and Linux static file serving need forward slashes and absolute paths.
	re = regexp.MustCompile(`(?i)href="([^"]+?)\.(zip|rpm|bin|exe|rar|tgz|gz|sit|sea|tar)"`)
	html = re.ReplaceAllStringFunc(html, func(m string) string {
		matches := re.FindStringSubmatch(m)
		if len(matches) < 3 {
			return m
		}
		link := strings.ReplaceAll(matches[1], `\`, `/`)
		ext := strings.ToLower(matches[2])

		if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") || strings.HasPrefix(link, "mailto:") {
			return m
		}
		if strings.HasPrefix(link, "/") {
			return `href="` + link + `.` + ext + `"`
		}
		return `href="/` + link + `.` + ext + `"`
	})

	// Per-page
	if alias == "index.htm" {

		// Add inline styles
		re = regexp.MustCompile(`</head>`)
		html = re.ReplaceAllString(html, `
				<style>
					tr th:last-child, tr td:last-child {
						padding: 0;
					}
					tr:first-child th, tr:first-child td {
						font-weight: 400;
						color: #EEEEEE;
						background-color: unset;
						font-size: 14px;
					}
				</style>
			</head>
			`)

		re = regexp.MustCompile(`<span class="text-white">FalconFly Central</span>`)
		html = re.ReplaceAllString(html, `<span class="logo_text">FalconFly Central</span>`)
	}

	if alias == "3dfx.htm" || alias == "identify-3dfx.htm" {
		// Add inline styles
		re = regexp.MustCompile(`src="img\/ger_link.jpg"`)
		html = re.ReplaceAllString(html, `src="img/ger_link.jpg" width="50"`)

		// Add inline styles
		re = regexp.MustCompile(`</head>`)
		html = re.ReplaceAllString(html, `
				<style>
					img[src="3dfxlogo.jpg"] {
						margin: -6px;
						box-shadow: 0 0 20px 5px #01010f;
						padding: 0px;
						width: 112px;
					}
				</style>
			</head>
			`)

	}

	// include not equal
	if alias == "news" {
		// Add inline styles
		re = regexp.MustCompile(`</head>`)
		html = re.ReplaceAllString(html, `
				<style>
					td:first-of-type img[width="320"],td:first-of-type img[width="400"] {margin: 0px -15px;padding: 5px;}
				</style>
			</head>
			`)
	}

	if alias == "links.htm" {
		// Add inline styles
		re = regexp.MustCompile(`</head>`)
		html = re.ReplaceAllString(html, `
				<style>
					td:first-of-type img[width="200"] {margin: 0px -15px;padding: 5px;}
				</style>
			</head>
			`)
	}

	if alias == "patches.htm" {
		// Add inline styles
		re = regexp.MustCompile(`</head>`)
		html = re.ReplaceAllString(html, `
				<style>
					td:nth-child(2){padding: 5px;}
				</style>
			</head>
			`)
	}

	// Remove newlines
	re = regexp.MustCompile(`(\s\s+)`)
	html = re.ReplaceAllString(html, ` `)

	return html
}
