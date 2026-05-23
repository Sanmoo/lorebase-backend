package application

import (
	"sort"

	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

func mediaDetailsWithFallback(refs []ports.MediaReference, found map[string]ports.MediaDetails) map[string]ports.MediaDetails {
	out := make(map[string]ports.MediaDetails, len(refs))
	for _, ref := range refs {
		key := ports.MediaKey(ref.MediaType, ref.MediaId)
		detail, ok := found[key]
		if !ok {
			detail = ports.MediaDetails{MediaId: ref.MediaId, MediaType: ref.MediaType, Title: ref.FallbackTitle, PosterUrl: ref.FallbackPosterUrl}
		}
		if detail.Title == "" {
			detail.Title = ref.FallbackTitle
		}
		if detail.PosterUrl == "" {
			detail.PosterUrl = ref.FallbackPosterUrl
		}
		out[key] = detail
	}
	return out
}

func commonGenres(viewerGenres, candidateGenres valueobject.GenreVector) []string {
	genres := make([]string, 0)
	for genre := range viewerGenres {
		if _, ok := candidateGenres[genre]; ok {
			genres = append(genres, genre)
		}
	}
	sort.Strings(genres)
	return genres
}

func commonMediaDetails(viewerMedia, candidateMedia []ports.MediaSummary) ([]string, []ports.MediaReference) {
	viewerMediaSet := make(map[string]bool, len(viewerMedia))
	for _, media := range viewerMedia {
		viewerMediaSet[ports.MediaKey(media.MediaType, media.MediaId)] = true
	}

	ids := make([]string, 0)
	refs := make([]ports.MediaReference, 0)
	for _, media := range candidateMedia {
		key := ports.MediaKey(media.MediaType, media.MediaId)
		if !viewerMediaSet[key] {
			continue
		}
		ids = append(ids, media.MediaId)
		refs = append(refs, ports.MediaReference{MediaId: media.MediaId, MediaType: media.MediaType, FallbackTitle: media.Title, FallbackPosterUrl: media.Poster})
	}
	return ids, refs
}
