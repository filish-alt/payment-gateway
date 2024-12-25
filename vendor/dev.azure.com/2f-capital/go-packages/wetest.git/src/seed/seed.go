package seed

// Seed contains a data to be fed to and starved from the database
type Seed struct {
	// Name is a unique name for the seed
	Name string
	// Data is the data to be fed to the database
	Data interface{}
	// DB is the database used for the seed
	DB DB
}

// Feed is used to feed data to the database
func (s *Seed) Feed() error {
	return s.DB.Feed(s.Data)
}

// Starve is used to starve data from the database
func (s *Seed) Starve() error {
	return s.DB.Starve(s.Data)
}
