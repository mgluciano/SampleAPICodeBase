package core

import (
	"database/sql"
	"errors"
	"log"

	"github.com/go-sql-driver/mysql"
)

type Video struct{
	Id int	`json:"id"`
	Slug string  `json:"slug"`
}

func PostVideo (id int64, slug string) (int64, error) {
	if Db == nil {
	  InitDB();
	}
	log.Printf("Insert Video %d, %s\n", id, slug)

	var res sql.Result
	var err error
	if id > 0 {
		res, err = Db.Exec("UPDATE video SET slug = ? WHERE ID = ? ", slug, id)
	} else {
		res, err = Db.Exec("INSERT INTO video (slug) VALUES (?)", slug)
	}
	
	if err != nil {
		if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
			return -1, errors.New("Video Already Added")
		}
		return -1, err
	} 
	
	if id <= 0 {
		return res.LastInsertId()
	}

	return id, err
}

func ListVideoSlugs () ([]string, error) {
	slugs := []string{}
	if Db == nil {
	  InitDB();
	}
	// Prepare statement for inserting data
	rows, err := DbR.Query("SELECT slug FROM video ORDER BY ID DESC");
	
	if err != nil {
		log.Printf("List Video Error: %s\n", err.Error())
		return slugs, err
	}
	defer rows.Close()

	for rows.Next() {
		slug := ""
		err := rows.Scan(&slug)
		if err != nil {
			log.Printf("List Video Error: %s\n", err.Error())
			return slugs, err
		}
		slugs = append(slugs, slug)
	}

	return slugs, err
}

func ListVideo () ([]*Video, error) {
	videos := make([]*Video, 0)
	if Db == nil {
	  InitDB();
	}
	// Prepare statement for inserting data
	rows, err := DbR.Query("SELECT * FROM video ORDER BY ID DESC");
	
	if err != nil {
		log.Printf("List Video Error: %s\n", err.Error())
		return videos, err
	}
	defer rows.Close()

	for rows.Next() {
		v := new(Video)
		err := rows.Scan(&v.Id, &v.Slug)
		if err != nil {
			log.Printf("List Video Error: %s\n", err.Error())
			return videos, err
		}
		videos = append(videos, v)
	}

	return videos, err
}

func DeleteVideo (id int64) (error) {
	if Db == nil {
	  InitDB();
	}
	log.Printf("Delete Video %d\n", id)
	
	_, err := Db.Exec("DELETE FROM video WHERE id = ? ", id)

	return err
}