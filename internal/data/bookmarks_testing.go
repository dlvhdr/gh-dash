package data

// NewBookmarkStoreForTesting creates a bookmark store backed by the given file path, or kept only in memory, if the
// path is empty.
func NewBookmarkStoreForTesting(filePath string) *NotificationIDStore {
	return &NotificationIDStore{
		ids:      make(map[string]bool),
		filePath: filePath,
		name:     "bookmarks",
	}
}

// OverrideBookmarkStoreForTesting replaces the singleton bookmark store with the given store. It returns a function
// that restores the original store.
func OverrideBookmarkStoreForTesting(store *NotificationIDStore) func() {
	// Ensure the singleton is initialized so sync.Once has fired.
	GetBookmarkStore()
	old := bookmarkStore
	bookmarkStore = store
	return func() { bookmarkStore = old }
}
