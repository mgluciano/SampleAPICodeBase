package core

import (
    "fmt"
    "log"
//    "database/sql"
    _ "github.com/go-sql-driver/mysql"

)

// Defaults
type Religion struct {
  Id      int
  Religion  string
}

func GetReligion () ([]*Religion, error) {
    if(Debug =="true"){log.Println("in GetReligion 1 id")}
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }

    if(Debug =="true"){log.Print("Successfuly Connected to \n")}

        rows, err := DbR.Query("SELECT * FROM religion ")
          if(Debug =="true"){
            log.Print("in GetReligion 2")
          }

          if err != nil {
              return nil, err
              if(Debug =="true"){log.Print("in GetReligion error")}
          }
          defer rows.Close()

          rnes := make([]*Religion, 0)
          for rows.Next() {
              re := new(Religion)
              err := rows.Scan(&re.Id,&re.Religion)
        //       re.Id=1
        //       re.Religion="Guess"

              if(Debug =="true"){
                log.Printf("in GetReligionId=%d,Religion=%s\n",re.Id,re.Religion)
              }
              if err != nil {
                  return nil, err
              }
              rnes = append(rnes, re)
          }
          if err = rows.Err(); err != nil {
              return nil, err
          }
          return rnes, nil
}

func GetVillagersReligion (id string) ([]*Religion, error) {
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }


    if(Debug =="true"){
      log.Print("Successfuly Connected to \n")
    }

    rows, err := DbR.Query(`SELECT re.id,re.religion
      FROM villager_religion vr, religion re
      WHERE re.id=vr.religion_id AND villager_id =?`,id)

    if(Debug =="true"){
      fmt.Println("in GetVillagersReligion")
    }

    if err != nil {
        if(Debug =="true"){log.Printf("in GetVillagersReligion error%v\n",err)}
        return nil, err
    }
    defer rows.Close()

    rnes := make([]*Religion, 0)
    for rows.Next() {
        re := new(Religion)
        err := rows.Scan(&re.Id,&re.Religion)

        if(Debug =="true"){log.Printf("in GetReligionId=%d,Religion=%s\n",re.Id,re.Religion)}
        if err != nil {
            return nil, err
        }
        rnes = append(rnes, re)
    }
    if err = rows.Err(); err != nil {
        return nil, err
    }
    return rnes, nil
}

func AddVillagersReligion (re_id string,vid string) (error){

  // Prepare statement for inserting data
  if(Debug =="true"){log.Printf("In AddVillagersReligion Successfuly reid=->%s<-vid=->%s<-  \n",re_id,vid)}
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

  _ , err := Db.Query(`INSERT INTO villagelibrary.villager_religion
    (villager_id, religion_id) VALUES (?,?)`, vid,re_id)

  if err != nil {
    if(Debug =="true"){
      log.Printf("Error in INSERT INTO villagelibrary.villager_religion %s",err)
    }
    return err
  }
  return nil
}
/*

func PostReligion (g string ) ([]*Religion, error) {
    // Prepare statement for inserting data
  if(Debug =="true"){log.Printf("PostReligion_Adding, religion %s!\n", g)}
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
    InitDB();
  }

	stmtIns, err := Db.Prepare("INSERT INTO religion (religion) VALUES (?)") // ? = placeholder
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}
	defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

  // Execute insert statement
  _, err = stmtIns.Exec(g) // Insert passed string g
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  // Execute Select statement
  rows, err := DbR.Query("SELECT * FROM religion")
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  rnes := make([]*Religion, 0)
  for rows.Next() {
      re := new(Religion)
      err := rows.Scan(&re.Id,&re.Religion)
      if err != nil {
          return nil, err
      }
      rnes = append(rnes, re)
  }
  if err = rows.Err(); err != nil {
      return nil, err
  }
  return rnes, nil
}

func DeleteReligion (g string ) ([]*Religion, error) {
    // Prepare statement for inserting data
  if Db == nil {
    if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
    InitDB();
  }

	stmtIns, err := Db.Prepare("DELETE FROM religion WHERE religion=?") // ? = placeholder
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}
	defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

  // Execute insert statement
  _, err = stmtIns.Exec(g) // Insert passed string g
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  // Execute Select statement
  rows, err := DbR.Query("SELECT * FROM religion")
	if err != nil {
		panic(err.Error()) // proper error handling instead of panic in your app
	}

  rnes := make([]*Religion, 0)
  for rows.Next() {
      re := new(Religion)
      err := rows.Scan(&re.Id,&re.Religion)
      if err != nil {
          return nil, err
      }
      rnes = append(rnes, re)
  }
  if err = rows.Err(); err != nil {
      return nil, err
  }
  return rnes, nil
}

*/
