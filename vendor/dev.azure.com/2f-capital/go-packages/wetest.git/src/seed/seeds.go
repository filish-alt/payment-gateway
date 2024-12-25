package seed

import (
	"log"
)

// SetupBatchSeeds initializes a batch of seeds with the given database. seeds with existing databases are not changed
func SetupBatchSeeds(db DB, seeds []Seed) []Seed {
	for i := 0; i < len(seeds); i++ {
		if seeds[i].DB == nil {
			seeds[i].DB = db
		} else {
			log.Printf("Seed %s already has a database assigned", seeds[i].Name)
		}
	}
	return seeds
}

// FeedSeeds feeds many seeds to the database. it returns an error as soon as one of the seeds fails
func FeedSeeds(seeds []Seed) error {
	for _, seed := range seeds {
		if err := seed.Feed(); err != nil {
			return err
		}
	}
	return nil
}

// StarveSeeds starves many seeds from the database. it returns an error as soon as one of the seeds fails
func StarveSeeds(seeds []Seed) error {
	for _, seed := range seeds {
		if err := seed.Starve(); err != nil {
			return err
		}
	}
	return nil
}
