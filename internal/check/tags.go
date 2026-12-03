package check

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// TagAsksFirst is the tag that check keeps in step with the [confirm]
// attribute of the recipe.
const TagAsksFirst = "asks-first"

// TagNeedsSudo is the tag that check expects on a recipe whose own lines run a
// command as root.
const TagNeedsSudo = "needs-sudo"

// rootCommand finds a command that runs another as root, as a word of its own
// at the start of a command: after the line start, a space, ;, &, |, ( or a
// backtick. sudo-rs and the like are not matched: a dash is part of the word.
var rootCommand = regexp.MustCompile("(?:^|[\\s;&|(`])(sudo|doas|pkexec|run0)(?:$|[\\s;)])")

// quoted matches a quoted string on one line, which is text and not a command.
var quoted = regexp.MustCompile(`'[^']*'|"[^"]*"`)

// unsafeWithReadOnly are the tags that contradict read-only.
var unsafeWithReadOnly = []string{"destructive", "spends", "production"}

// tagsRules reports the claims a command's tags make against each other and,
// for asks-first, against the recipe. A tag is acted on, so a stale one is
// worse than stale prose. check does not guess any other tag from the recipe
// and does not warn on a tag outside the recommended vocabulary: the schema
// accepts any string, and a reader treats a tag it does not know as unknown.
//
// registry-tags (a contradiction or a duplicate) is a warning. tags-confirm
// (asks-first and [confirm] disagree) is a warning too, since a script can
// ask by itself, and a recipe silences it with
// [metadata('justz-ignore', 'tags-confirm')]. An extra entry has no recipe, so
// it gets no confirm rule.
//
// tags-sudo (the recipe's own lines run sudo, doas, pkexec or run0, and tags
// does not have needs-sudo) is a warning in one direction only: a script the
// recipe calls can run sudo where check cannot see it, so the tag without a
// match is fine.
func tagsRules(entries []registryEntry, items []item) []Finding {
	byPath := map[string]item{}
	for _, it := range items {
		if it.nested() {
			continue // nested modules have no registry group, and would shadow the parent recipe
		}
		byPath[pathOf(it.Group, it.Name)] = it
	}
	var out []Finding
	for _, e := range entries {
		subject := fmt.Sprintf("%s.%s", e.Group, e.Key)
		has := map[string]bool{}
		dup := map[string]bool{}
		for _, t := range e.Tags {
			if strings.TrimSpace(t) == "" {
				continue // help drops a blank tag too
			}
			if has[t] && !dup[t] {
				dup[t] = true
				out = append(out, Finding{Rule: RuleTags, Severity: Warning, Subject: subject,
					Message: fmt.Sprintf("tags has %q more than once", t),
					Fix:     "keep one of each tag"})
			}
			has[t] = true
		}
		if has["read-only"] {
			for _, bad := range unsafeWithReadOnly {
				if has[bad] {
					out = append(out, Finding{Rule: RuleTags, Severity: Warning, Subject: subject,
						Message: fmt.Sprintf("tags has read-only and %s, which contradict each other", bad),
						Fix:     fmt.Sprintf("remove read-only or %s: an agent must not run a command as safe when it is not", bad)})
				}
			}
		}

		it, ok := byPath[e.path()]
		if e.Extra || !ok {
			continue
		}
		ignored := ignoredCheckRules(it.R)
		if !ignored[RuleTagsSudo] && !has[TagNeedsSudo] {
			if cmd := runsAsRoot(it.R); cmd != "" {
				out = append(out, Finding{Rule: RuleTagsSudo, Severity: Warning, Subject: subject,
					Message: "the recipe runs " + cmd + ", but tags does not have " + TagNeedsSudo,
					Fix:     `add "` + TagNeedsSudo + `" to tags, or add [metadata('` + IgnoreKey + `', '` + RuleTagsSudo + `')] to the recipe`})
			}
		}
		if ignored[RuleTagsConfirm] {
			continue
		}
		confirm := hasConfirm(it.R)
		switch {
		case confirm && !has[TagAsksFirst]:
			out = append(out, Finding{Rule: RuleTagsConfirm, Severity: Warning, Subject: subject,
				Message: "the recipe has [confirm], but tags does not have " + TagAsksFirst,
				Fix:     `add "` + TagAsksFirst + `" to tags, or add [metadata('` + IgnoreKey + `', '` + RuleTagsConfirm + `')] to the recipe`})
		case !confirm && has[TagAsksFirst]:
			out = append(out, Finding{Rule: RuleTagsConfirm, Severity: Warning, Subject: subject,
				Message: "tags has " + TagAsksFirst + ", but the recipe has no [confirm]",
				Fix:     `add [confirm] to the recipe, or remove the tag, or add [metadata('` + IgnoreKey + `', '` + RuleTagsConfirm + `')] if the script asks by itself`})
		}
	}
	return out
}

// hasConfirm reports whether the recipe has the [confirm] attribute, which
// the dump writes as {"confirm": null} or {"confirm": "Really?"}.
func hasConfirm(r recipe) bool {
	if hasAttribute(r, "confirm") {
		return true
	}
	for _, raw := range r.Attributes {
		var s string
		if json.Unmarshal(raw, &s) == nil && s == "confirm" {
			return true
		}
	}
	return false
}

// runsAsRoot returns the first command of the recipe's own lines that runs
// another as root, or "". It reads the text of each line, not interpolations,
// and skips comments and quoted text. A script the recipe calls is not read.
func runsAsRoot(r recipe) string {
	for _, line := range r.Body {
		parts, ok := line.([]any)
		if !ok {
			continue
		}
		var b strings.Builder
		for _, p := range parts {
			if s, ok := p.(string); ok {
				b.WriteString(s)
			} else {
				b.WriteString(" x ") // an interpolation is a value, not a command name
			}
		}
		text := strings.TrimSpace(b.String())
		text = strings.TrimLeft(text, "@-") // just's quiet and ignore-error prefixes
		text = strings.TrimSpace(text)
		if strings.HasPrefix(text, "#") {
			continue
		}
		if m := rootCommand.FindStringSubmatch(quoted.ReplaceAllString(text, "''")); m != nil {
			return m[1]
		}
	}
	return ""
}
