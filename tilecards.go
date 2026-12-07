package kfui

// TileCardsPath is the path of the card pool of the Cards tile on the
// gallery host. The gallery serves TileCards as JSON there. The landing page
// reads the pool and shows TileFanCards of its cards as a fan of images.
const TileCardsPath = "/og/tile-cards.json"

// TileFanCards is the number of cards in the fan of the Cards tile.
const TileFanCards = 5

// The size of a card image in the bucket, in pixels.
const (
	CardImageWidth  = 300
	CardImageHeight = 420
)

// TileCards is the card pool of the Cards tile: the image URLs of random
// English card fronts in the public bucket.
type TileCards struct {
	Images []string `json:"images"`
}

// TileCardsURL returns the URL of the card pool on the gallery host.
func TileCardsURL() string {
	a, _ := AppByID(Gallery)

	return a.Origin() + TileCardsPath
}
