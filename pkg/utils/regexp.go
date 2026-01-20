package utils

import "regexp"

func RegexpMatchParams(r *regexp.Regexp, str string) (p map[string]string) {
	if r == nil {
		return nil
	}

	if str == "" {
		return nil
	}

	p = make(map[string]string)
	matches := r.FindStringSubmatch(str)
	for i, name := range r.SubexpNames() {
		if i > 0 && i <= len(matches) {
			p[name] = matches[i]
		}
	}

	return p
}
