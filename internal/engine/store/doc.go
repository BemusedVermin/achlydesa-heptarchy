// Package store holds the entities and the fields, tags and relations content declares for them, as
// one dense column per declared field. Entities are rows recycled through a free list; a UID finds
// its row, and queries come back in UID order.
package store
