package application

import "github.com/lorebase/lorebase-backend/social-context/internal/ports"

func mediaDetailsWithFallback(refs []ports.MediaReference, found map[string]ports.MediaDetails) map[string]ports.MediaDetails {
	out := make(map[string]ports.MediaDetails, len(refs))
	for _, ref := range refs {
		key := ports.MediaKey(ref.MediaType, ref.MediaId)
		detail, ok := found[key]
		if !ok {
			detail = ports.MediaDetails{MediaId: ref.MediaId, MediaType: ref.MediaType, Title: ref.FallbackTitle, PosterUrl: ""}
		}
		if detail.Title == "" {
			detail.Title = ref.FallbackTitle
		}
		out[key] = detail
	}
	return out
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
		refs = append(refs, ports.MediaReference{MediaId: media.MediaId, MediaType: media.MediaType, FallbackTitle: media.Title})
	}
	return ids, refs
}
