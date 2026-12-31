// Package schema emits the JSON Schema an editor uses for completion and
// inline errors, via the yaml-language-server header in menubar.yaml.
package schema

import (
	"encoding/json"
	"fmt"
)

// JSON is the schema for menubar.yaml. It mirrors what spec.Parse accepts;
// where the two could drift, spec.Parse is the authority.
func JSON() string { return body }

// hole matches one whole {{ }} hole, as node.HoleEnd reads it: a }} inside a CEL
// string does not close it, and a quote in a // comment opens no string. Every
// pattern that knows of holes is built from it. It is spelled as it stands inside
// a JSON string, and has no lookaround, which Go's regexp lacks. Where a string
// marked raw holds a backslash, it can take a hole HoleEnd would not.
const (
	hole = `\\{\\{` + holeText + `(` + holeLone + `(//` + holeNote + `|/))?\\}\\}`

	// holeOpen is a {{ that nothing closes, which is text like any other.
	holeOpen = `\\{\\{` + holeText + holeLone + `(//` + holeNote + `\\}?|/?('([^'\\\\]|\\\\[\\s\\S])*|\"([^\"\\\\]|\\\\[\\s\\S])*)?\\\\?)$`

	// holeText is all of a hole but an ending / or comment.
	holeText = `(` + holeLone + `(/?([^}/'\"]|` + holeName + `|` + holeString + `)|//` + holeNote + `\\}?\\n))*`

	// holeLone is any run of } and / with neither doubled, up to a last }.
	holeLone = `\\}?(/\\})*`
	// holeNote is what follows the // of a comment.
	holeNote = `([^\\n}]|\\}[^\\n}])*`
	// holeName is an escaped field name, whose // opens no comment.
	holeName = `\\x60[A-Za-z0-9_./ -]+\\x60`
	// holeString is a CEL string, single or triple quoted. One marked raw needs a
	// form of its own only when it ends in a backslash.
	holeString = `'([^'\\\\]|\\\\[\\s\\S])*'|'''('{0,2}([^'\\\\]|\\\\[\\s\\S]))*'''|[rR]'[^']*\\\\'|[rR]'''('{0,2}[^'])*\\\\'''|` +
		`\"([^\"\\\\]|\\\\[\\s\\S])*\"|\"\"\"(\"{0,2}([^\"\\\\]|\\\\[\\s\\S]))*\"\"\"|[rR]\"[^\"]*\\\\\"|[rR]\"\"\"(\"{0,2}[^\"])*\\\\\"\"\"`
)

// The parts of a CEL expression written bare, outside any hole, spelled as hole
// is.
const (
	// celComment is a comment, which ends with its line.
	celComment = `//[^\\n]*(\\n|$)`

	// celOpens matches an expression up to a {{ that no string or comment holds.
	// It steps over whole ones, so it reads a string only as CEL does, where
	// holeString may also take ''' for an empty string and a quote. The r of a raw
	// string and the / of a division are each held back until what follows says
	// they are that. An expression it cannot follow is left to the build.
	celOpens = `^(` + celLead + `([rR]*` + celPlain + `|` + celComment + `|` + celString + `|[rR]` + celRaw + `))*[rR]*/?\\{\\{`
	celPlain = `[^'\"{/rR]`
	celLead  = `([rR]*(/\\{?|\\{/?))?`
	// An empty string takes the character behind it, which shows it is not the
	// start of a triple quote.
	celString = `'''('{0,2}([^'\\\\]|\\\\[\\s\\S]))*'''|'([^'\\\\]|\\\\[\\s\\S])+'|''` + celPlain +
		`|\"\"\"(\"{0,2}([^\"\\\\]|\\\\[\\s\\S]))*\"\"\"|\"([^\"\\\\]|\\\\[\\s\\S])+\"|\"\"` + celPlain
	celRaw = `('''('{0,2}[^'])*'''|'[^']+'|''` + celPlain + `|\"\"\"(\"{0,2}[^\"])*\"\"\"|\"[^\"]+\"|\"\"` + celPlain + `)`
)

// The parts of an http URL, as net/url takes them and node.CheckHTTPURL limits
// them, spelled as hole is. urlUser, urlHost, urlZone and urlPath match one
// character or escape.
const (
	urlUser = `[A-Za-z0-9._~!$&'()*+,;=:@-]|%[0-9A-Fa-f]{2}`
	urlHost = `[^\\x00-\\x20\\x7f/?#@:\\[\\]<>\"{}|\\\\^\\x60%]|%(25|[89A-Fa-f][0-9A-Fa-f])`
	urlZone = `[^\\x00-\\x20\\x7f/?#@\\[\\]{}|\\\\^\\x60%]|%[0-9A-Fa-f]{2}`
	urlPath = `[^\\x00-\\x1f\\x7f%?#]|%[0-9A-Fa-f]{2}`
	urlIPv6 = `\\[[0-9A-Fa-f.]*:[0-9A-Fa-f:.]*(%25(` + urlZone + `)+)?\\]`
	urlPort = `0*([1-9][0-9]{0,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5])`

	urlScheme = `[Hh][Tt][Tt][Pp][Ss]?`
	// urlServer is the host, which a URL has to have, and its port.
	urlServer = `(` + urlIPv6 + `|(` + urlHost + `)+)(:(` + urlPort + `)?)?`
	// urlTail is all that follows. net/url checks no escape in a query, and takes
	// a control character in a fragment.
	urlTail = `(/(` + urlPath + `)*)?(\\?[^\\x00-\\x1f\\x7f#]*)?(#([^%]|%[0-9A-Fa-f]{2})*)?`
)

// The same parts in a URL that may have holes, as node.CheckHTTPURLHoles reads
// them. A hole right after a % is the rest of an escape.
const (
	// holeStart is the scheme, which a hole may finish, and the user.
	holeStart = `(` + urlScheme + `|` + schemeStart + hole + `)://(((%[0-9A-Fa-f]?)?` + hole + `|` + urlUser + `)*@)?`
	// holeIPv6 is what may stand ahead of the first hole in a bracketed host.
	holeIPv6 = `\\[([0-9A-Fa-f]{0,4}[:.])*([0-9A-Fa-f]{0,4}|[0-9A-Fa-f]{0,4}%(25(` + urlZone + `)*(%[0-9A-Fa-f]?)?)?)`
	// holeEnds is a host, and a port if it has one, up to a hole that may give the
	// / that ends them, so what is written behind it may be any path.
	holeEnds = `((` + urlHost + `)*(%[89A-Fa-f]?)?|((` + urlHost + `)+|` + urlIPv6 + `):(` + urlPort + `|0*)|` + urlIPv6 + `|` + holeIPv6 + `)` + hole
	// holePath, holeQuery and holeFragment stop at a {{ that is no hole's.
	holePath     = `(\\{?([^\\x00-\\x1f\\x7f%?#{]|%[0-9A-Fa-f]{2})|(\\{?%[0-9A-Fa-f]?)?` + hole + `)*(\\{|` + holeOpen + `)?`
	holeQuery    = `(\\{?[^\\x00-\\x1f\\x7f#{]|` + hole + `)*(\\{|` + holeOpen + `)?`
	holeFragment = `(\\{?([^%{]|%[0-9A-Fa-f]{2})|(\\{?%[0-9A-Fa-f]?)?` + hole + `)*(\\{|` + holeOpen + `)?`

	// holeBadPort is a URL whose port is past 65535 by the digits written around
	// its holes, or is a plain 0. What is written behind a hole is no path when it
	// reads as one of these.
	holeBadPort = holeStart + `(((%[89A-Fa-f]?)?` + hole + `|` + urlHost + `)+|(` + urlIPv6 + `|` + holeIPv6 + hole + `(` + urlZone + `|(%[0-9A-Fa-f]?)?` + hole + `)*\\])(` + hole + `)*):(0+|(0|` + hole + `)*(` +
		`[1-9]` + holes + `([0-9]` + holes + `){5,}|[7-9]` + holes + `([0-9]` + holes + `){4}|6` + holes + `(` +
		`[6-9]` + holes + `([0-9]` + holes + `){3}|5` + holes + `(` +
		`[6-9]` + holes + `([0-9]` + holes + `){2}|5` + holes + `(` +
		`[4-9]` + holes + `[0-9]` + holes + `|3` + holes + `[6-9]` + holes + `)))))([/?#]|$)`
	holes = `(` + hole + `)*`

	// schemeStart is as much of http or https as may stand ahead of a hole that
	// supplies the rest.
	schemeStart = `([Hh]([Tt]([Tt]([Pp][Ss]?)?)?)?)?`
)

// The pieces of a quoted number out of its range, which each number-or-expression
// field refuses as it would the number unquoted, spelled as hole is. They know
// only plain decimals, and stop at the digits a float64 can tell apart, so what
// they miss is left to the build and nothing it takes is refused.
const (
	fraction  = `\\.[0-9]{0,12}[1-9][0-9]*`
	negative  = `-0*([1-9][0-9]{0,99}(\\.[0-9]*)?|` + fraction + `)`
	notFinite = `[nN][aA][nN]|[+-]?[iI][nN][fF]([iI][nN][iI][tT][yY])?`
)

// swiftName is a Swift identifier. Not every editor's regexp engine knows \p{L},
// so it takes any character outside ASCII, where the build takes only letters,
// marks and digits.
const swiftName = `[^\\x00-@\\[-^\\x60{-\\x7f][^\\x00-/:-@\\[-^\\x60{-\\x7f]*`

const body = `{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "title": "menubar.yaml",
  "description": "A macOS menu bar app, generated by perch.",
  "type": "object",
  "required": ["app"],
  "additionalProperties": false,
  "not": {"anyOf": [
    {"required": ["app", "menu"], "properties": {"app": {"required": ["gutter"], "properties": {"gutter": {"enum": [false]}}}, "menu": {"contains": {"type": "object", "required": ["toggle"]}}}},
    {"required": ["app", "status"], "properties": {"app": {"required": ["tint"], "properties": {"tint": {"$ref": "#/definitions/symbolTint"}}}, "status": {"contains": {"type": "object", "required": ["icon"], "not": {"required": ["tint"]}, "properties": {"icon": {"$ref": "#/definitions/artwork"}}}}}},
    {"required": ["app", "status"], "properties": {"app": {"required": ["icon"], "properties": {"icon": {"$ref": "#/definitions/artwork"}}}, "status": {"contains": {"type": "object", "required": ["tint"], "not": {"required": ["icon"]}, "properties": {"tint": {"$ref": "#/definitions/symbolTint"}}}}}},
    {"required": ["app", "window"], "properties": {"app": {"required": ["hotkey"], "properties": {"hotkey": {"pattern": "^(cmd\\+[acmhqrvwxz]|(cmd\\+opt|opt\\+cmd)\\+[hq]|(cmd\\+shift|shift\\+cmd)\\+z)$"}}}}},
    {"required": ["app", "window"], "properties": {"app": {"required": ["hotkey"], "properties": {"hotkey": {"pattern": "^(cmd\\+[-0]|(cmd\\+shift|shift\\+cmd)\\+=)$"}}}, "window": {"required": ["zoom"]}}}
  ]},
  "properties": {
    "app": {
      "type": "object",
      "required": ["name", "id", "icon", "interval"],
      "additionalProperties": false,
      "not": {"required": ["icon", "tint"], "properties": {"icon": {"$ref": "#/definitions/artwork"}, "tint": {"$ref": "#/definitions/symbolTint"}}},
      "properties": {
        "name": {"type": "string", "pattern": "^[^./\\x00][^/\\x00]*$", "description": "Bundle and executable name; one path component under ~/Applications."},
        "id": {"type": "string", "pattern": "^[A-Za-z0-9][A-Za-z0-9._-]*$", "description": "Bundle identifier, e.g. dev.example.menubar."},
        "icon": {"description": "An SF Symbol name, or {asset: <name>} for a .png in menubar/Icons. It takes no {{ }} holes.", "oneOf": [{"type": "string", "pattern": "\\S", "not": {"pattern": "\\{\\{"}}, {"type": "object", "required": ["asset"], "additionalProperties": false, "properties": {"asset": {"type": "string", "pattern": "^[A-Za-z0-9_-]+$"}}}]},
        "tint": {"$ref": "#/definitions/tint"},
        "interval": {"$ref": "#/definitions/duration", "description": "Poll interval, e.g. 5s or 1m30s."},
        "sign": {"type": "string", "description": "Keychain code signing identity for the .app. Omit to sign ad-hoc."},
        "gutter": {"type": "boolean", "description": "false drops the menu's checkmark column, so its rows sit left. A toggle: item then has nowhere to draw and is refused."},
        "hotkey": {"$ref": "#/definitions/shortcut", "description": "A shortcut that opens the menu from any app, e.g. cmd+shift+space: modifiers (cmd, opt, ctrl, shift) joined by + before one key, in lowercase. It needs cmd, opt or ctrl unless the key is f1 to f20. With a window:, it cannot be a shortcut the window's menus use."},
        "quit": {
          "type": "array",
          "description": "What quitting asks first. First matching rule wins; the last takes no when:.",
          "anyOf": [{"maxItems": 0}, {"contains": {"not": {"required": ["when"]}}}],
          "items": {
            "type": "object",
            "required": ["confirm"],
            "additionalProperties": false,
            "properties": {
              "when": {"type": "string", "pattern": "\\S", "description": "CEL condition; omit on the last rule."},
              "confirm": {"type": "string", "pattern": "\\S", "description": "The question. {{ }} holes are CEL."},
              "detail": {"type": "string", "description": "The smaller text under it. {{ }} holes are CEL."},
              "buttons": {
                "type": "array",
                "description": "Offered in order; the first is the default, Cancel is implicit and last.",
                "items": {
                  "type": "object",
                  "required": ["text"],
                  "additionalProperties": false,
                  "not": {"anyOf": [
                    {"required": ["run"], "anyOf": [{"required": ["open"]}, {"required": ["post"]}, {"required": ["agent"]}, {"required": ["swift"]}]},
                    {"required": ["open"], "anyOf": [{"required": ["post"]}, {"required": ["agent"]}, {"required": ["swift"]}]},
                    {"required": ["post"], "anyOf": [{"required": ["agent"]}, {"required": ["swift"]}]},
                    {"required": ["agent", "swift"]}
                  ]},
                  "properties": {
                    "text": {"type": "string", "pattern": "\\S", "not": {"pattern": "^\\s*[Cc][Aa][Nn][Cc][Ee][Ll]\\s*$"}, "description": "The label. Cancel is taken: perch adds it itself."},
                    "run": {"$ref": "#/definitions/argv"},
                    "open": {"$ref": "#/definitions/path"},
                    "post": {"type": "object", "required": ["url"], "additionalProperties": false, "properties": {"url": {"$ref": "#/definitions/postURL"}, "body": {}}},
                    "agent": {"type": "string", "pattern": "^([A-Za-z_][A-Za-z0-9_]*\\.){1,2}(start|stop|restart|enable|disable)$", "not": {"pattern": "^self\\."}},
                    "swift": {"type": "string", "pattern": "^` + swiftName + `\\.` + swiftName + `$", "not": {"pattern": "^Swift\\."}}
                  }
                }
              }
            }
          }
        }
      }
    },
    "watch": {
      "type": "object",
      "description": "Named sources, polled concurrently every interval.",
      "propertyNames": {"pattern": "^([A-Za-z]|_+[A-Za-z0-9])[A-Za-z0-9_]*$", "not": {"enum": ["it", "self", "query", "init", "Type", "Protocol", "as", "break", "const", "continue", "else", "false", "for", "function", "if", "import", "in", "let", "loop", "namespace", "null", "package", "return", "true", "var", "void", "while"]}},
      "additionalProperties": {
        "type": "object",
        "additionalProperties": false,
        "oneOf": [
          {"required": ["run"]},
          {"required": ["http"]},
          {"required": ["exists"]},
          {"required": ["launchagent"]}
        ],
        "not": {"anyOf": [
          {"required": ["plist"], "not": {"required": ["launchagent"]}},
          {"required": ["timeout"], "not": {"required": ["run"]}},
          {"required": ["json"], "anyOf": [{"required": ["exists"]}, {"required": ["launchagent"]}]},
          {"required": ["shape"], "not": {"required": ["json"]}},
          {"required": ["shape", "json"], "properties": {"json": {"enum": [false]}}}
        ]},
        "properties": {
          "run": {"$ref": "#/definitions/watchArgv", "description": "argv, never a shell. It takes no holes: {{ }} is passed as written."},
          "http": {"$ref": "#/definitions/httpURL", "description": "An http or https URL; .ok is a 2xx."},
          "exists": {"$ref": "#/definitions/path", "description": "Path; binds .ok only."},
          "launchagent": {"type": "string", "pattern": "^[A-Za-z0-9][A-Za-z0-9._-]*$", "description": "A launchd label, e.g. dev.example.worker. Binds .installed, .loaded, .running, .enabled, .pid, .label, .plist, .domain, .target."},
          "plist": {"$ref": "#/definitions/path", "description": "Where the LaunchAgent file is; defaults to ~/Library/LaunchAgents/<label>.plist. Needs launchagent."},
          "timeout": {"$ref": "#/definitions/duration", "description": "How long the command may run before it is stopped, e.g. 2m. Defaults to 1m. Needs run."},
          "json": {"type": "boolean", "description": "Decode the output into .data. Needs run or http."},
          "shape": {"$ref": "#/definitions/shape", "description": "What the output looks like: string, int, double, bool, any, objects, and [T]. Needs json: true."}
        }
      }
    },
    "state": {
      "type": "array",
      "description": "Named states, first match wins. The last takes no condition and is the fallback, so exactly one state always holds.",
      "anyOf": [{"maxItems": 0}, {"contains": {"additionalProperties": {"type": "null"}}}],
      "items": {
        "type": "object",
        "minProperties": 1,
        "maxProperties": 1,
        "additionalProperties": {"type": ["string", "null"], "pattern": "\\S", "description": "CEL condition reaching this state; omit on the last one."},
        "propertyNames": {"pattern": "^([A-Za-z]|_+[A-Za-z0-9])[A-Za-z0-9_]*$", "not": {"enum": ["it", "self", "query", "init", "Type", "Protocol", "as", "break", "const", "continue", "else", "false", "for", "function", "if", "import", "in", "let", "loop", "namespace", "null", "package", "return", "true", "var", "void", "while"]}}
      }
    },
    "use": {
      "type": "object",
      "description": "Named uses of templates. Each takes exactly one template, and its arguments.",
      "propertyNames": {"pattern": "^([A-Za-z]|_+[A-Za-z0-9])[A-Za-z0-9_]*$", "not": {"enum": ["it", "self", "query", "init", "Type", "Protocol", "as", "break", "const", "continue", "else", "false", "for", "function", "if", "import", "in", "let", "loop", "namespace", "null", "package", "return", "true", "var", "void", "while"]}},
      "additionalProperties": {
        "type": "object",
        "minProperties": 1,
        "maxProperties": 1,
        "propertyNames": {"pattern": "^[A-Za-z_][A-Za-z0-9_]*$"},
        "additionalProperties": {"type": ["object", "null"], "propertyNames": {"pattern": "^[A-Za-z_][A-Za-z0-9_]*$"}, "additionalProperties": {"type": ["string", "number", "boolean"]}}
      }
    },
    "status": {
      "type": "array",
      "description": "First matching rule wins. An outlet item places the uses' status rules.",
      "items": {
        "oneOf": [
          {
            "type": "object",
            "additionalProperties": false,
            "not": {"required": ["icon", "tint"], "properties": {"icon": {"$ref": "#/definitions/artwork"}, "tint": {"$ref": "#/definitions/symbolTint"}}},
            "properties": {
              "when": {"type": "string", "pattern": "\\S", "description": "CEL condition; omit to always match."},
              "icon": {"description": "An SF Symbol name, or {asset: <name>} for a .png in menubar/Icons. It takes no {{ }} holes.", "oneOf": [{"type": "string", "pattern": "\\S", "not": {"pattern": "\\{\\{"}}, {"type": "object", "required": ["asset"], "additionalProperties": false, "properties": {"asset": {"type": "string", "pattern": "^[A-Za-z0-9_-]+$"}}}]},
              "tint": {"$ref": "#/definitions/tint", "description": "Replaces app.tint while this rule holds."},
              "dim": {"type": "boolean"},
              "badge": {"type": "string", "pattern": "\\S", "description": "CEL expression shown beside the icon."}
            }
          },
          {"$ref": "#/definitions/outletMark"},
          {"$ref": "#/definitions/namedOutlet"}
        ]
      }
    },
    "window": {
      "type": "object",
      "description": "One WebKit window, opened from a menu item.",
      "required": ["url"],
      "additionalProperties": false,
      "properties": {
        "url": {"allOf": [{"$ref": "#/definitions/httpURL"}], "not": {"pattern": "` + hole + `"}, "description": "The page the window loads: an http or https URL, e.g. http://localhost:4747. It takes no {{ }} holes."},
        "title": {"type": "string", "not": {"pattern": "` + hole + `"}, "description": "Window title; defaults to app.name. It takes no {{ }} holes."},
        "size": {"type": "array", "minItems": 2, "maxItems": 2, "items": {"type": "integer", "minimum": 1}, "description": "[width, height] in points; defaults to [1024, 768]."},
        "zoom": {
          "type": "object",
          "description": "Page zoom bounds, min below max, which must take in 1.0, the size the window opens at. Omit for no zoom controls.",
          "required": ["min", "max", "step"],
          "additionalProperties": false,
          "properties": {
            "min": {"type": "number", "exclusiveMinimum": 0, "maximum": 1},
            "max": {"type": "number", "minimum": 1},
            "step": {"type": "number", "exclusiveMinimum": 0}
          },
          "not": {"required": ["min", "max"], "properties": {"min": {"minimum": 1}, "max": {"maximum": 1}}}
        }
      }
    },
    "menu": {"$ref": "#/definitions/menu"}
  },
  "definitions": {
    "shortcut": {"type": "string", "pattern": "^(((cmd|opt|ctrl|shift)\\+)*f([1-9]|1[0-9]|20)|((cmd|opt|ctrl|shift)\\+)*(cmd|opt|ctrl)\\+((cmd|opt|ctrl|shift)\\+)*([a-z0-9]|space|return|tab|escape|delete|forwarddelete|left|right|up|down|home|end|pageup|pagedown|[-=;',./\u0060\\[\\]\\\\]))$", "not": {"pattern": "cmd\\+.*cmd\\+|opt\\+.*opt\\+|ctrl\\+.*ctrl\\+|shift\\+.*shift\\+"}, "description": "Modifiers (cmd, opt, ctrl, shift), each at most once, joined by + before one key."},
    "argv": {"type": "array", "minItems": 1, "items": [{"type": ["string", "number", "boolean"], "pattern": "\\S", "not": {"type": "string", "pattern": "\\x00|^="}}], "additionalItems": {"type": ["string", "number", "boolean"], "not": {"type": "string", "pattern": "\\x00"}}, "contains": {"not": {"type": "string", "pattern": "^\\s*$|^(([^={/]|\\{[^={])([^={]|\\{[^={]|` + hole + `)*)?\\{?="}}, "description": "argv, never a shell. Strings like LANG=C ahead of the command set variables for it; one that starts with / is the command. An unquoted number or boolean is passed as written."},
    "watchArgv": {"type": "array", "minItems": 1, "items": [{"type": ["string", "number", "boolean"], "pattern": "\\S", "not": {"type": "string", "pattern": "\\x00|^="}}], "additionalItems": {"type": ["string", "number", "boolean"], "not": {"type": "string", "pattern": "\\x00"}}, "contains": {"not": {"type": "string", "pattern": "^\\s*$|^=|^[^/][\\s\\S]*="}}, "description": "argv, never a shell, passed as written: {{ }} is no hole here. Strings like LANG=C ahead of the command set variables for it; one that starts with / is the command. An unquoted number or boolean is passed as its text."},
    "path": {"type": "string", "pattern": "^[^\\x00]*[^\\s\\x00][^\\x00]*$", "description": "A path, or a URL where one is opened."},
    "httpURL": {"type": "string", "pattern": "^` + urlScheme + `://((` + urlUser + `)*@)?` + urlServer + urlTail + `$", "description": "An http or https URL with a host. A port is 1 to 65535."},
    "postURL": {"type": "string", "description": "An http or https URL. {{ }} holes are CEL, and one ahead of the host can supply the rest of the scheme, the host or both.", "not": {"pattern": "^` + holeBadPort + `"}, "anyOf": [{"pattern": "^` + holeStart + `(` + holeEnds + holePath + `|` + urlServer + `(/` + holePath + `)?)(\\?` + holeQuery + `)?(#` + holeFragment + `)?$"}, {"pattern": "^` + schemeStart + hole + `($|[^:]|:($|[^/]|/($|[^/])))"}, {"pattern": "^` + urlScheme + `:/?` + hole + `"}]},
    "duration": {"type": "string", "pattern": "^\\+?(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|\u00b5s|\u03bcs|ms|s|m|h))+$", "not": {"pattern": "^[^1-9]*$"}, "description": "A positive Go duration, e.g. 5s or 1m30s."},
    "systemColor": {"type": "string", "enum": ["red", "orange", "yellow", "green", "mint", "teal", "cyan", "blue", "indigo", "purple", "pink", "brown", "gray"]},
    "iconColor": {
      "description": "#rrggbb or a macOS system color; {{ }} holes are CEL. An empty color, or one that resolves to nothing, is left out.",
      "oneOf": [
        {"type": "string", "pattern": "^(#[0-9a-fA-F]{6})?$"},
        {"$ref": "#/definitions/systemColor"},
        {"type": "string", "pattern": "` + hole + `"}
      ]
    },
    "tintColor": {
      "description": "#rrggbb, #rrggbbaa, or a macOS system color, which shifts between a light and a dark menu bar.",
      "oneOf": [
        {"type": "string", "pattern": "^#[0-9a-fA-F]{6}([0-9a-fA-F]{2})?$"},
        {"$ref": "#/definitions/systemColor"}
      ]
    },
    "tint": {
      "description": "A color on the status item, to tell this app from others. A color alone draws a dot.",
      "oneOf": [
        {"$ref": "#/definitions/tintColor"},
        {
          "type": "object",
          "required": ["color"],
          "additionalProperties": false,
          "not": {"anyOf": [
            {"required": ["style"], "properties": {"style": {"enum": ["glyph", "accent", "chip"]}}, "anyOf": [{"required": ["size"]}, {"required": ["corner"]}]},
            {"required": ["wrap"], "not": {"required": ["style"]}},
            {"required": ["wrap", "style"], "properties": {"style": {"enum": ["dot", "glyph", "accent"]}}},
            {"required": ["opacity"], "properties": {"color": {"pattern": "^#[0-9a-fA-F]{8}$"}}}
          ]},
          "properties": {
            "color": {"$ref": "#/definitions/tintColor"},
            "style": {"enum": ["dot", "glyph", "accent", "chip"], "description": "dot: a dot on one corner. glyph: the whole symbol. accent: the symbol's secondary layer. chip: a patch behind the icon. Default dot."},
            "size": {"enum": ["small", "medium", "large"], "description": "The dot's size, on style dot only. Default small."},
            "corner": {"enum": ["bottom-right", "bottom-left", "top-right", "top-left"], "description": "Where the dot sits, on style dot only. Default bottom-right."},
            "wrap": {"enum": ["icon", "all"], "description": "What a chip covers, on style chip only: the icon, or the icon and the badge. Default icon."},
            "menu": {"type": "boolean", "description": "Tint the dropdown's glass too, in the same color and opacity. Default false."},
            "opacity": {"oneOf": [{"type": "number", "minimum": 0, "maximum": 1}, {"type": "string", "pattern": "\\S", "not": {"pattern": "^\\s*(` + negative + `|\\+?0*(([2-9]|[1-9][0-9]{1,99})(\\.[0-9]*)?|1` + fraction + `)|` + notFinite + `)\\s*$"}}], "description": "The color's opacity from 0 to 1, or a CEL expression giving one. Replaces the chip's default 0.35; not beside a #rrggbbaa color, which sets it already."}
          }
        }
      ]
    },
    "shape": {
      "description": "What a command prints: string, int, double, bool, any, objects, and [T].",
      "oneOf": [
        {"type": "string", "enum": ["string", "int", "double", "bool", "any"]},
        {"type": "array", "minItems": 1, "maxItems": 1, "items": {"$ref": "#/definitions/shape"}},
        {"type": "object", "propertyNames": {"pattern": "^([A-Za-z]|_+[A-Za-z0-9])[A-Za-z0-9_]*$", "not": {"enum": ["self", "init", "Type", "Protocol", "as", "break", "const", "continue", "else", "false", "for", "function", "if", "import", "in", "let", "loop", "namespace", "null", "package", "return", "true", "var", "void", "while"]}}, "additionalProperties": {"$ref": "#/definitions/shape"}}
      ]
    },
    "menu": {
      "type": "array",
      "items": {
        "oneOf": [
          {"type": "string", "enum": ["separator", "outlet"]},
          {
            "type": "object",
            "not": {"anyOf": [
              {"required": ["header"], "properties": {"header": {"not": {"$ref": "#/definitions/never"}}}, "anyOf": [{"required": ["toggle"]}, {"required": ["key"], "properties": {"key": {"minLength": 1}}}]},
              {"required": ["run"], "anyOf": [{"required": ["open"]}, {"required": ["post"]}, {"required": ["quit"], "properties": {"quit": {"enum": [true]}}}, {"required": ["agent"]}, {"required": ["swift"]}, {"required": ["window"]}]},
              {"required": ["open"], "anyOf": [{"required": ["post"]}, {"required": ["quit"], "properties": {"quit": {"enum": [true]}}}, {"required": ["agent"]}, {"required": ["swift"]}, {"required": ["window"]}]},
              {"required": ["post"], "anyOf": [{"required": ["quit"], "properties": {"quit": {"enum": [true]}}}, {"required": ["agent"]}, {"required": ["swift"]}, {"required": ["window"]}]},
              {"required": ["quit"], "properties": {"quit": {"enum": [true]}}, "anyOf": [{"required": ["agent"]}, {"required": ["swift"]}, {"required": ["window"]}]},
              {"required": ["agent"], "anyOf": [{"required": ["swift"]}, {"required": ["window"]}]},
              {"required": ["swift"], "anyOf": [{"required": ["window"]}]},
              {"allOf": [{"anyOf": [{"required": ["menu"], "properties": {"menu": {"minItems": 1}}}, {"required": ["toggle"]}, {"required": ["header"], "properties": {"header": {"$ref": "#/definitions/always"}}}]}], "anyOf": [{"required": ["run"]}, {"required": ["open"]}, {"required": ["post"]}, {"required": ["quit"], "properties": {"quit": {"enum": [true]}}}, {"required": ["agent"]}, {"required": ["swift"]}, {"required": ["window"]}]},
              {"required": ["menu"], "properties": {"menu": {"minItems": 1}}, "anyOf": [{"required": ["toggle"]}, {"required": ["header"], "properties": {"header": {"$ref": "#/definitions/always"}}}]},
              {"required": ["field"], "anyOf": [{"required": ["text"], "properties": {"text": {"minLength": 1}}}, {"required": ["icon"]}, {"required": ["badges"], "properties": {"badges": {"minItems": 1}}}, {"required": ["size"]}, {"required": ["indent"]}, {"required": ["weight"], "properties": {"weight": {"minLength": 1}}}, {"required": ["subtitle"], "properties": {"subtitle": {"minLength": 1}}}, {"required": ["key"], "properties": {"key": {"minLength": 1}}}, {"required": ["header"]}, {"required": ["enabled"]}, {"required": ["toggle"]}, {"required": ["menu"], "properties": {"menu": {"minItems": 1}}}, {"required": ["quit"], "properties": {"quit": {"enum": [true]}}}, {"required": ["agent"]}, {"required": ["window"]}, {"not": {"anyOf": [{"required": ["run"]}, {"required": ["open"]}, {"required": ["post"]}, {"required": ["swift"]}]}}]},
              {"required": ["key"], "properties": {"key": {"minLength": 1}}, "anyOf": [{"required": ["each"]}, {"required": ["menu"], "properties": {"menu": {"minItems": 1}}}, {"not": {"anyOf": [{"required": ["run"]}, {"required": ["open"]}, {"required": ["post"]}, {"required": ["quit"], "properties": {"quit": {"enum": [true]}}}, {"required": ["agent"]}, {"required": ["swift"]}, {"required": ["window"]}, {"required": ["toggle"]}]}}]},
              {"anyOf": [{"required": ["run"]}, {"required": ["open"]}, {"required": ["post"]}, {"required": ["quit"], "properties": {"quit": {"enum": [true]}}}, {"required": ["agent"]}, {"required": ["swift"]}, {"required": ["window"]}, {"required": ["toggle"]}], "not": {"anyOf": [{"required": ["field"]}, {"required": ["icon"]}, {"required": ["text"], "properties": {"text": {"pattern": "\\S"}}}, {"required": ["subtitle"], "properties": {"subtitle": {"pattern": "\\S"}}}, {"required": ["badges"], "properties": {"badges": {"minItems": 1}}}, {"anyOf": [{"required": ["agent"]}, {"required": ["toggle"]}], "not": {"required": ["text"]}}]}},
              {"required": ["gutter", "menu"], "properties": {"gutter": {"enum": [false]}, "menu": {"contains": {"type": "object", "required": ["toggle"]}}}}
            ]},
            "dependencies": {"gutter": {"required": ["menu"], "properties": {"menu": {"minItems": 1}}}},
            "additionalProperties": false,
            "properties": {
              "text": {"type": "string", "description": "Label; {{ }} holes are CEL."},
              "toggle": {"type": "string", "pattern": "^\\s*(!\\s*)?([A-Za-z_][A-Za-z0-9_]*\\.){1,2}enabled\\s*$", "not": {"pattern": "^\\s*(!\\s*)?self\\."}, "description": "A checkmark item: <watch>.enabled shows whether a launchagent watch's job starts at login, and clicking flips it. !<watch>.enabled shows the checkmark the other way round."},
              "field": {"type": "string", "description": "A search field; this is its placeholder, which may be empty. Enter fires the item's run, open, post or swift with the typed text bound as query. It takes one of those, and no text, look, key, toggle or submenu. {{ }} holes are CEL."},
              "icon": {"description": "An SF Symbol name, {symbol: <name>, fg: <color>, bg: <color>} for a colored symbol, or {asset: <name>} for a .png in menubar/Icons, drawn beside the label. {{ }} holes are CEL; a name that resolves to nothing draws no icon.", "oneOf": [{"type": "string", "pattern": "\\S"}, {"type": "object", "required": ["symbol"], "additionalProperties": false, "properties": {"symbol": {"type": "string", "pattern": "\\S"}, "fg": {"$ref": "#/definitions/iconColor"}, "bg": {"$ref": "#/definitions/iconColor"}}}, {"type": "object", "required": ["asset"], "additionalProperties": false, "properties": {"asset": {"type": "string", "pattern": "^([A-Za-z0-9_-]|` + hole + `)+$"}}}]},
              "badges": {"description": "Pills beside the label: a list of {text, symbol, fg, bg, at, plain}, each taking {{ }} holes, or a CEL expression naming such a list. A badge is not drawn when its text resolves to nothing and it has no symbol macOS knows.", "oneOf": [{"type": "string", "pattern": "\\S", "not": {"pattern": "` + celOpens + `"}}, {"type": "array", "items": {"type": "object", "anyOf": [{"required": ["text"], "properties": {"text": {"pattern": "[^\n\r\u000b\f\u0085\u2028\u2029]"}}}, {"required": ["symbol"], "properties": {"symbol": {"minLength": 1}}}], "not": {"required": ["plain", "bg"], "properties": {"plain": {"enum": [true]}, "bg": {"minLength": 1}}}, "additionalProperties": false, "properties": {"text": {"type": "string"}, "symbol": {"type": "string", "description": "An SF Symbol drawn before the text, in the badge's ink. {{ }} holes are CEL."}, "fg": {"$ref": "#/definitions/iconColor"}, "bg": {"$ref": "#/definitions/iconColor"}, "at": {"description": "Which side of the label. Default end. {{ }} holes are CEL, and one that gives neither start nor end is end.", "anyOf": [{"enum": ["start", "end"]}, {"type": "string", "pattern": "` + hole + `"}]}, "plain": {"description": "Draw the text as a run of the label, in fg or the secondary label color, with tabular digits and no pill. true takes no bg; a condition in one {{ }} hole may sit beside one, which is not drawn while it holds.", "anyOf": [{"type": "boolean"}, {"type": "string", "pattern": "^\\s*` + hole + `\\s*$", "not": {"pattern": "\\{\\{\\s*\\}\\}\\s*$"}}]}}}}]},
              "size": {"description": "The label's font size in points, 6 to 32, or a CEL expression giving one; 0 or less is the menu's own, 13. Badges scale with it.", "oneOf": [{"type": "number", "maximum": 0}, {"type": "number", "minimum": 6, "maximum": 32}, {"type": "string", "pattern": "\\S", "not": {"pattern": "^\\s*(\\+?0*([1-5](\\.[0-9]{0,14})?|` + fraction + `|(3[3-9]|[4-9][0-9]|[1-9][0-9]{2,99})(\\.[0-9]*)?|32` + fraction + `)|` + notFinite + `)\\s*$"}}]},
              "weight": {"description": "The label's font weight; {{ }} holes are CEL, and a name that resolves to nothing is regular.", "anyOf": [{"enum": ["ultralight", "thin", "light", "regular", "medium", "semibold", "bold", "heavy", "black"]}, {"type": "string", "pattern": "` + hole + `"}]},
              "indent": {"description": "Indent level 0 to 15, or a CEL expression giving one.", "oneOf": [{"type": "number", "minimum": 0, "maximum": 15}, {"type": "string", "pattern": "\\S", "not": {"pattern": "^\\s*(` + negative + `|\\+?0*((1[6-9]|[2-9][0-9]|[1-9][0-9]{2,99})(\\.[0-9]*)?|15` + fraction + `)|` + notFinite + `)\\s*$"}}]},
              "enabled": {"type": ["string", "boolean"], "pattern": "\\S", "description": "CEL condition: whether the item is live. Default: live when it acts or opens a submenu."},
              "subtitle": {"type": "string", "description": "A smaller second line under the label (macOS 14.4 and later, or 15 beside badges:, size: or weight:). {{ }} holes are CEL."},
              "key": {"$ref": "#/definitions/shortcut", "description": "A shortcut while the menu is open, like cmd+r. Only on an item with an action or a toggle:, and not on a header, a submenu, or an each: item or anything in its submenu."},
              "header": {"type": ["string", "boolean"], "pattern": "\\S", "description": "CEL condition: draw the item as a section header (macOS 14 and later). header: true takes no action or submenu; a condition may share the item with either, which is dropped where it holds. A header takes no key: or toggle:."},
              "gutter": {"type": "boolean", "description": "false drops the checkmark column of the submenu this item opens. Needs menu; a toggle: item in it then has nowhere to draw and is refused."},
              "separator": {"type": ["string", "boolean"], "pattern": "\\S", "description": "CEL condition: while it holds, a separator line is drawn before this item (the item still shows), so an each: can split its rows into groups. An each:'s first row takes none, and a leading or doubled one is dropped like any separator."},
              "when": {"type": "string", "pattern": "\\S", "description": "CEL condition deciding whether the item appears."},
              "each": {"type": "string", "pattern": "\\S", "description": "CEL list expression; the element binds to it."},
              "menu": {"$ref": "#/definitions/menu"},
              "run": {"$ref": "#/definitions/argv", "description": "argv, never a shell."},
              "open": {"$ref": "#/definitions/path", "description": "URL or path."},
              "post": {
                "type": "object",
                "required": ["url"],
                "additionalProperties": false,
                "properties": {"url": {"$ref": "#/definitions/postURL"}, "body": {}}
              },
              "quit": {"type": "boolean"},
              "agent": {"type": "string", "pattern": "^([A-Za-z_][A-Za-z0-9_]*\\.){1,2}(start|stop|restart|enable|disable)$", "not": {"pattern": "^self\\."}, "description": "<watch> or <use>.<watch>, then .start, .stop, .restart, .enable or .disable."},
              "swift": {"type": "string", "pattern": "^` + swiftName + `\\.` + swiftName + `$", "not": {"pattern": "^Swift\\."}, "description": "A static method in menubar/Sources/, written Type.method."},
              "window": {"enum": ["open", "close", "reload"], "description": "Act on the declared window."}
            }
          },
          {"$ref": "#/definitions/namedOutlet"}
        ]
      }
    },
    "artwork": {"description": "An icon that is a .png, which has no layers to recolor.", "type": "object", "required": ["asset"]},
    "symbolTint": {"description": "A tint that recolors a symbol's layers, which artwork does not have.", "type": "object", "required": ["style"], "properties": {"style": {"enum": ["glyph", "accent"]}}},
    "always": {"description": "A condition that is literally true.", "anyOf": [{"enum": [true]}, {"type": "string", "pattern": "^([\\s(]|` + celComment + `)*true([\\s)]|` + celComment + `)*$"}]},
    "never": {"description": "A condition that is literally false.", "anyOf": [{"enum": [false]}, {"type": "string", "pattern": "^([\\s(]|` + celComment + `)*false([\\s)]|` + celComment + `)*$"}]},
    "outletMark": {"type": "string", "enum": ["outlet"], "description": "The default outlet: where uses' fragments land."},
    "namedOutlet": {
      "type": "object",
      "required": ["outlet"],
      "additionalProperties": false,
      "properties": {"outlet": {"type": ["string", "null"], "pattern": "^[A-Za-z_][A-Za-z0-9_]*$", "description": "A named outlet; a use's fragment of that name lands here."}}
    }
  }
}
`

// paramHole is a string holding a ${param}. A template's every scalar value is
// filled before it is parsed, so any of them may be one. A $ ahead of it escapes
// it, however many there are: $${param} and $$${param} are both filled with none.
var paramHole = map[string]any{"type": "string", "pattern": `(^|[^$])\$\{[A-Za-z_][A-Za-z0-9_]*\}`, "description": "A ${param} hole, filled before the template is parsed."}

// paramFirst is an argv string that opens with a ${param}, after any {{ }} holes.
// What fills it may start with a /, which makes the string a command whatever =
// it holds. A param further in cannot change what the string is.
var paramFirst = unquoted(`^(` + hole + `)*\\$\\{[A-Za-z_][A-Za-z0-9_]*\\}`)

// watchParamFirst is paramFirst for a watch, whose braces are text.
const watchParamFirst = `^\$\{[A-Za-z_][A-Za-z0-9_]*\}`

// unquoted is a pattern spelled as it stands inside a JSON string, as hole is,
// decoded.
func unquoted(pattern string) string {
	var s string
	if err := json.Unmarshal([]byte(`"`+pattern+`"`), &s); err != nil {
		panic("schema: " + err.Error())
	}
	return s
}

// TemplateJSON is the schema for a template file. It is cut from JSON rather
// than written again, so a watch, state, rule or item means the same in both.
func TemplateJSON() string {
	var doc map[string]any
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		panic("schema: " + err.Error())
	}
	props, _ := doc["properties"].(map[string]any)
	defs, _ := doc["definitions"].(map[string]any)
	if props == nil || defs == nil {
		panic("schema: TemplateJSON: the schema has no properties or definitions")
	}

	statusRule, ok := deepCopy(at(props, "status", "items", "oneOf", 0)).(map[string]any)
	if !ok {
		panic("schema: TemplateJSON: status.items.oneOf.0 is not an object")
	}
	statusRule["required"] = []string{"when"}

	menuItem, ok := deepCopy(at(defs, "menu", "items", "oneOf", 1)).(map[string]any)
	if !ok {
		panic("schema: TemplateJSON: definitions.menu.items.oneOf.1 is not an object")
	}
	fields := at(menuItem, "properties").(map[string]any)
	fields["menu"] = map[string]any{"$ref": "#/definitions/templateMenu"}
	// The template's own watches are all an item in it can name, and self is how.
	fields["agent"] = map[string]any{
		"type":        "string",
		"pattern":     `^self\.[A-Za-z_][A-Za-z0-9_]*\.(start|stop|restart|enable|disable)$`,
		"description": "self.<watch>, then .start, .stop, .restart, .enable or .disable.",
	}
	fields["toggle"] = map[string]any{
		"type":        "string",
		"pattern":     `^\s*(!\s*)?self\.[A-Za-z_][A-Za-z0-9_]*\.enabled\s*$`,
		"description": "A checkmark item: self.<watch>.enabled shows whether a launchagent watch's job starts at login, and clicking flips it. !self.<watch>.enabled shows the checkmark the other way round.",
	}
	defs["templateMenu"] = map[string]any{
		"type": "array",
		"items": map[string]any{
			"oneOf": []any{
				map[string]any{"type": "string", "enum": []string{"separator"}},
				menuItem,
			},
		},
	}

	outletNames := map[string]any{"pattern": "^[A-Za-z_][A-Za-z0-9_]*$"}
	tmpl := map[string]any{
		"$schema":              doc["$schema"],
		"title":                "perch template",
		"description":          "A template a menubar.yaml reaches under use:.",
		"type":                 "object",
		"additionalProperties": false,
		"definitions":          defs,
		"properties": map[string]any{
			"params": map[string]any{
				"type":                 "object",
				"description":          "Parameter names and their defaults; ~ makes one required.",
				"propertyNames":        map[string]any{"pattern": "^[A-Za-z_][A-Za-z0-9_]*$"},
				"additionalProperties": map[string]any{"type": []string{"string", "number", "boolean", "null"}},
			},
			"watch": at(props, "watch"),
			"state": at(props, "state"),
			"status": map[string]any{
				"type":                 "object",
				"description":          "Outlet names to status rules; default is the default outlet. Every rule needs when:.",
				"propertyNames":        outletNames,
				"additionalProperties": map[string]any{"type": "array", "items": statusRule},
			},
			"menu": map[string]any{
				"type":                 "object",
				"description":          "Outlet names to menu items; default is the default outlet.",
				"propertyNames":        outletNames,
				"additionalProperties": map[string]any{"$ref": "#/definitions/templateMenu"},
			},
		},
	}
	for name, opens := range map[string]string{"argv": paramFirst, "watchArgv": watchParamFirst} {
		argv := at(defs, name).(map[string]any)
		argv["contains"] = map[string]any{"anyOf": []any{argv["contains"], map[string]any{"type": "string", "pattern": opens}}}
	}
	for _, name := range []string{"watch", "state", "status", "menu"} {
		acceptParamsWithin(at(tmpl, "properties", name).(map[string]any))
	}
	acceptParamsWithin(map[string]any{"definitions": defs})
	defs["param"] = paramHole
	out, err := json.MarshalIndent(tmpl, "", "  ")
	if err != nil {
		panic("schema: " + err.Error())
	}
	return string(out) + "\n"
}

// acceptParams returns schema s, widened to take a paramHole wherever it would
// refuse one. Keys are never filled, so propertyNames stay as they are.
func acceptParams(s any) any {
	m, ok := s.(map[string]any)
	if !ok {
		return s
	}
	acceptParamsWithin(m)
	if !refusesHole(m) {
		return m
	}
	widened := map[string]any{"anyOf": []any{m, map[string]any{"$ref": "#/definitions/param"}}}
	if d, ok := m["description"]; ok {
		widened["description"] = d
	}
	return widened
}

// acceptParamsWithin widens what s holds but not s itself. A oneOf's branches
// are widened only within, since two widened branches would both match a hole.
func acceptParamsWithin(s map[string]any) {
	for _, key := range []string{"properties", "definitions"} {
		if m, ok := s[key].(map[string]any); ok {
			for name, sub := range m {
				m[name] = acceptParams(sub)
			}
		}
	}
	for _, key := range []string{"items", "additionalProperties"} {
		if _, ok := s[key].(map[string]any); ok {
			s[key] = acceptParams(s[key])
		}
	}
	for _, key := range []string{"oneOf", "anyOf"} {
		branches, _ := s[key].([]any)
		for _, b := range branches {
			if m, ok := b.(map[string]any); ok {
				acceptParamsWithin(m)
			}
		}
	}
	if not, ok := s["not"].(map[string]any); ok {
		spareParams(not)
	}
}

// spareParams keeps s, what a not refuses, from matching a property that holds
// a ${param}: plain: true refuses a bg:, but ${bg} may be filled with nothing.
func spareParams(s map[string]any) {
	props, _ := s["properties"].(map[string]any)
	for name, sub := range props {
		props[name] = map[string]any{"allOf": []any{sub, map[string]any{"not": map[string]any{"$ref": "#/definitions/param"}}}}
	}
	for _, key := range []string{"allOf", "anyOf"} {
		branches, _ := s[key].([]any)
		for _, b := range branches {
			spareParams(b.(map[string]any))
		}
	}
	// A not inside a not says what the item needs, which a hole may be.
	if not, ok := s["not"].(map[string]any); ok {
		acceptParamsWithin(not)
	}
}

// refusesHole reports whether a scalar schema refuses a string like "${x}".
func refusesHole(s map[string]any) bool {
	if _, ok := s["enum"]; ok {
		return true
	}
	if _, ok := s["pattern"]; ok {
		return true
	}
	for _, key := range []string{"oneOf", "anyOf"} {
		branches, _ := s[key].([]any)
		for _, b := range branches {
			if m, ok := b.(map[string]any); ok && refusesHole(m) {
				return true
			}
		}
	}
	var types []any
	switch t := s["type"].(type) {
	case string:
		types = []any{t}
	case []any:
		types = t
	}
	if len(types) == 0 {
		return false
	}
	for _, t := range types {
		if t == "string" || t == "object" || t == "array" {
			return false
		}
	}
	return true
}

// at walks a decoded JSON document by key (string) or index (int) and panics,
// naming the path, if a segment is missing — so a fragment TemplateJSON reads
// fails loudly rather than emitting null.
func at(v any, path ...any) any {
	for i, seg := range path {
		switch key := seg.(type) {
		case string:
			m, ok := v.(map[string]any)
			if !ok {
				panic(fmt.Sprintf("schema: TemplateJSON: %v: not an object", path[:i+1]))
			}
			if v, ok = m[key]; !ok {
				panic(fmt.Sprintf("schema: TemplateJSON: %v: missing", path[:i+1]))
			}
		case int:
			l, ok := v.([]any)
			if !ok || key < 0 || key >= len(l) {
				panic(fmt.Sprintf("schema: TemplateJSON: %v: missing", path[:i+1]))
			}
			v = l[key]
		default:
			panic(fmt.Sprintf("schema: TemplateJSON: bad path segment %v (%T)", seg, seg))
		}
	}
	return v
}

// deepCopy lets TemplateJSON edit a fragment without changing JSON()'s.
func deepCopy(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		panic("schema: " + err.Error())
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		panic("schema: " + err.Error())
	}
	return out
}
