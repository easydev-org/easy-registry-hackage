// Package hackage serves the hackage plain-HTTP package tree through easy-registry.
//
// hackage has no protocol of its own: a client fetches an index file and then the
// artefact it names. That is exactly the path-keyed pull-through cache the
// httpcache library implements, so this package is a thin pin: it registers
// the single tree "hackage".
package hackage

import hcache "github.com/easydev-org/easy-registry-httpcache"

func init() { hcache.Register("hackage") }
