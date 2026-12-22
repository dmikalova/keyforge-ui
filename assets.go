package kfui

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"sync"
)

// ImagesBase is the folder of the shared icons and art in the public
// bucket (keyforge-data ADR 0010).
const ImagesBase = PublicBucket + "images/"

// assetsJSON is the copy of the keyforge-data manifests (ADR 0016): each
// plain name under images/, such as icons/stat/tide.svg, with its hashed
// name. `mage assets:sync` updates it.
//
//go:embed assets.json
var assetsJSON []byte

var (
	assetNames = sync.OnceValue(func() map[string]string {
		m := map[string]string{}
		if err := json.Unmarshal(assetsJSON, &m); err != nil {
			panic("kfui: assets.json: " + err.Error())
		}

		return m
	})
	plainNames = sync.OnceValue(func() map[string]string {
		m := map[string]string{}
		for plain, hashed := range assetNames() {
			m[hashed] = plain
		}

		return m
	})
)

// assetURL is a bucket address of an icon or an art file, plain or hashed.
// Group 1 is the name without the hash and the extension, group 2 the
// extension.
var assetURL = regexp.MustCompile(
	regexp.QuoteMeta(ImagesBase) +
		`((?:icons|art)/[A-Za-z0-9_./-]+?)(?:\.[0-9a-f]{10})?(\.(?:svg|webp|png|jpe?g|pdf))`)

// Asset is the address of a file under images/, such as
// "icons/stat/tide.svg": its hashed name, so that a new version of the file
// gets a new address. A name that the manifest does not have keeps its
// plain address.
func Asset(path string) string {
	if h, ok := assetNames()[path]; ok {
		return ImagesBase + h
	}

	return ImagesBase + path
}

// Icon is the address of a shared icon, such as "stat/tide.svg".
func Icon(path string) string { return Asset("icons/" + path) }

// ArtURL is the address of a shared art file, such as "logo/kf.webp".
func ArtURL(path string) string { return Asset("art/" + path) }

// BucketURL is the address of a path in the public bucket. An icon or an art
// file, such as "images/art/logo/kf.webp", gets its hashed address.
func BucketURL(path string) string {
	if p, ok := strings.CutPrefix(path, "images/"); ok {
		return Asset(p)
	}

	return PublicBucket + path
}

// PlainAsset is the plain address of a hashed asset address, or the
// address as it is.
func PlainAsset(url string) string {
	if p, ok := strings.CutPrefix(url, ImagesBase); ok {
		if plain, ok := plainNames()[p]; ok {
			return ImagesBase + plain
		}
	}

	return url
}

// RewriteAssetURLs gives each bucket address of an icon or an art file in s
// the hashed name of the manifest. An address that the manifest does not
// have stays.
func RewriteAssetURLs(s string) string {
	return assetURL.ReplaceAllStringFunc(s, func(m string) string {
		p := assetURL.FindStringSubmatch(m)
		if h, ok := assetNames()[p[1]+p[2]]; ok {
			return ImagesBase + h
		}

		return m
	})
}
