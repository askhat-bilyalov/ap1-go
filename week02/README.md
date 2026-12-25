# Practice Week 2 — Book Catalog

The catalog uses a slice to store books in the order they were added.
A map stores book IDs and their positions in the slice, allowing fast lookup by ID.
Books are not stored twice, so updating a book requires changing only one record.
The catalog returns a copy of the slice to protect its internal data.

## Advanced exercises

Catalog is generally faster for searching among 100,000 books because
its map provides average O(1) lookup.
SliceCatalog uses a linear search with O(n) time complexity.

## Run

go run .