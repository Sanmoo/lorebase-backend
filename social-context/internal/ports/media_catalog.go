package ports

import "context"

type MediaReference struct {
	MediaId           string
	MediaType         string
	FallbackTitle     string
	FallbackPosterUrl string
}

type MediaDetails struct {
	MediaId   string `json:"mediaId"`
	MediaType string `json:"mediaType"`
	Title     string `json:"title"`
	PosterUrl string `json:"posterUrl"`
}

type MediaCatalogClient interface {
	BatchGetMedia(ctx context.Context, refs []MediaReference) (map[string]MediaDetails, error)
}

func MediaKey(mediaType, mediaId string) string { return mediaType + "#" + mediaId }
