package middleware

import (
	"mime"
	"strings"
)

type contentTypeMatch int

const (
	matchExact contentTypeMatch = iota
	matchPrefix
	matchSuffix
)

// bodyKind — как тело попадает в лог: не попадает, строкой или структурным JSON
type bodyKind int

const (
	bodySkipped bodyKind = iota
	bodyText
	bodyJSON
)

// contentTypeRules — единственное место, где решается, писать ли тело в лог и в каком виде;
// проверка идёт до первого совпадения
var contentTypeRules = []struct {
	pattern string
	match   contentTypeMatch
	kind    bodyKind
}{
	// text/* — весь класс: text/plain, text/html, text/csv
	{"text/", matchPrefix, bodyText},

	// Структурированные суффиксы RFC 6839: application/problem+json, application/atom+xml
	{"+json", matchSuffix, bodyJSON},
	{"+xml", matchSuffix, bodyText},

	// Текстовые application/*, не попадающие под правила выше; application/json здесь,
	// а не в суффиксах, потому что у него нет «+json» на конце
	{"application/json", matchExact, bodyJSON},
	{"application/xml", matchExact, bodyText},
	{"application/graphql", matchExact, bodyText},
	{"application/x-ndjson", matchExact, bodyText},
	{"application/x-www-form-urlencoded", matchExact, bodyText},
}

// classifyContentType отсекает двоичные потоки: файлы, multipart и protobuf в текстовом логе
// бесполезны; без Content-Type тело считается текстом — строка безопасна для любого содержимого
func classifyContentType(contentType string) bodyKind {
	if contentType == "" {
		return bodyText
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return bodySkipped
	}

	// text/event-stream — незавершающийся поток событий, в одну запись лога он не влезает
	if mediaType == "text/event-stream" {
		return bodySkipped
	}

	return matchContentType(mediaType)
}

func matchContentType(mediaType string) bodyKind {
	for _, rule := range contentTypeRules {
		var matched bool

		switch rule.match {
		case matchExact:
			matched = mediaType == rule.pattern
		case matchPrefix:
			matched = strings.HasPrefix(mediaType, rule.pattern)
		case matchSuffix:
			matched = strings.HasSuffix(mediaType, rule.pattern)
		}

		if matched {
			return rule.kind
		}
	}

	return bodySkipped
}
