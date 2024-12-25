package seed

// DB is the interface used to feed to and starve from the database
type DB interface {
	// Feed is used to create data in the database
	Feed(interface{}) error
	// Starve is used to delete data from the database
	Starve(interface{}) error
}
