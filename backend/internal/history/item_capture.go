package history

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"pvo.local/backend/internal/operations"
)

// Capture and CaptureMedia are records owned by the containing item. An
// occurrence identifies an independent record, whose content is not embedded.
type Capture struct {
	ID, ItemID, OriginalText string
	OccurrenceID             *string
	CapturedAt               *time.Time
	OriginalOrigins          []string
	Media                    []CaptureMedia
}

type CaptureMedia struct {
	ID, CaptureID, Kind, Locator string
	Notes                        *string
	LocatorOrigins, NotesOrigins []string
}

func appendItemCaptures(components []Component, item Item) ([]Component, error) {
	captures := slices.Clone(item.Captures)
	slices.SortFunc(captures, func(a, b Capture) int { return strings.Compare(a.ID, b.ID) })
	ids := map[string]bool{item.ID: true, item.CanonicalFormID: true}
	for _, capture := range captures {
		if !operations.ValidID(capture.ID) || ids[capture.ID] || capture.ItemID != item.ID {
			return nil, ErrInvalidItem
		}
		ids[capture.ID] = true
		for _, m := range capture.Media {
			if !operations.ValidID(m.ID) || ids[m.ID] || m.CaptureID != capture.ID {
				return nil, ErrInvalidItem
			}
			ids[m.ID] = true
		}
	}
	for _, capture := range captures {
		if capture.OriginalText == "" || utf8.RuneCountInString(capture.OriginalText) > 65536 {
			return nil, ErrInvalidItem
		}
		owned := []string{item.ID, capture.ID}
		key := "capture:" + capture.ID + ":"
		owner, err := scalar(key+"item", "capture.item.v1", item.ID, owned, owned...)
		if err != nil {
			return nil, ErrInvalidItem
		}
		original, err := scalar(key+"original_text", "capture.original_text.v1", capture.OriginalText, capture.OriginalOrigins, owned...)
		if err != nil {
			return nil, ErrInvalidItem
		}
		components = append(components, owner, original)
		if capture.OccurrenceID != nil {
			id := *capture.OccurrenceID
			if !operations.ValidID(id) || ids[id] {
				return nil, ErrInvalidItem
			}
			ref, err := scalar(key+"occurrence", "capture.occurrence.v1", id, []string{item.ID, capture.ID, id}, owned...)
			if err != nil {
				return nil, ErrInvalidItem
			}
			components = append(components, ref)
		}
		if capture.CapturedAt != nil {
			instant, err := capture.CapturedAt.UTC().MarshalText()
			if err != nil {
				return nil, ErrInvalidItem
			}
			value, err := scalar(key+"captured_at", "capture.captured_at.v1", string(instant), owned, owned...)
			if err != nil {
				return nil, ErrInvalidItem
			}
			components = append(components, value)
		}
		media := slices.Clone(capture.Media)
		slices.SortFunc(media, func(a, b CaptureMedia) int { return strings.Compare(a.ID, b.ID) })
		for _, m := range media {
			components, err = appendCaptureMedia(components, item.ID, m)
			if err != nil {
				return nil, err
			}
		}
	}
	return components, nil
}

func appendCaptureMedia(components []Component, itemID string, media CaptureMedia) ([]Component, error) {
	result, err := appendMediaComponents(components, "capture", media.CaptureID, []string{itemID, media.CaptureID, media.ID}, mediaFields{
		id: media.ID, kind: media.Kind, locator: media.Locator, notes: media.Notes,
		locatorOrigins: media.LocatorOrigins, notesOrigins: media.NotesOrigins,
	})
	if err != nil {
		return nil, ErrInvalidItem
	}
	return result, nil
}

type mediaFields struct {
	id, kind, locator            string
	notes                        *string
	locatorOrigins, notesOrigins []string
}

func appendMediaComponents(components []Component, ownerKind, ownerID string, owned []string, media mediaFields) ([]Component, error) {
	switch media.kind {
	case "audio", "image", "other":
	default:
		return nil, ErrInvalidProvenance
	}
	if strings.TrimSpace(media.locator) == "" {
		return nil, ErrInvalidProvenance
	}
	key := "media:" + media.id + ":"
	owner, err := scalar(key+ownerKind, "media."+ownerKind+".v1", ownerID, owned, owned...)
	if err != nil {
		return nil, err
	}
	kind, err := scalar(key+"kind", "media.kind.v1", media.kind, owned, owned...)
	if err != nil {
		return nil, err
	}
	components = append(components, owner, kind)
	return appendProvenanceText(components, "media", key, owned,
		contentField{"locator", &media.locator, 4096, media.locatorOrigins},
		contentField{"notes", media.notes, 65536, media.notesOrigins})
}
