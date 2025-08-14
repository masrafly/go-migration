package main

import (
	"go-migration/config"
	"log"
	"time"

	"github.com/go-faker/faker/v4"
	_ "github.com/go-sql-driver/mysql"
)

type Post struct {
	Title       string    `faker:"sentence"`
	Content     string    `faker:"paragraph"`
	Category    string    `faker:"word"`
	CreatedDate time.Time `faker:"-"`
	UpdatedDate time.Time `faker:"-"`
	Status      string    `faker:"oneof: Publish, Draft, Thrash"`
}

func main() {
	db, err := config.InitDBConnection()
	if err != nil {
		log.Fatal(err.Error())
	}
	log.Print("db connection success")
	defer db.Close()

	stmt, err := db.Prepare("INSERT INTO posts (title, content, category, created_date, updated_date, status) VALUES (?, ?, ?, ?, ?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	for i := range 100 {
		var post Post
		err := faker.FakeData(&post)
		if err != nil {
			log.Printf("Failed to generate fake data: %v", err)
			continue
		}

		post.CreatedDate = time.Now()
		post.UpdatedDate = time.Now()

		_, err = stmt.Exec(post.Title, post.Content, post.Category, post.CreatedDate, post.UpdatedDate, post.Status)
		if err != nil {
			log.Printf("Failed to insert data: %v", err)
			continue
		}
		log.Printf("Inserted post number %d successfully", i+1)
	}
	log.Println("Seeder complete.")
}
