package core

import (
    "fmt"
    "log"
    "errors"
    _ "github.com/go-sql-driver/mysql"

)

  // Defaults
  type Question struct {
      Id        int
      Question  string
      Radio     int
      Required  int
  }

func GetQuestion () ([]*Question, error) {
    if DbR == nil {
      if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
      InitDB();
    }

    sql := `SELECT q.*
    FROM questions q
    `
    rows, err := DbR.Query(sql)

    if err != nil {
        return nil, err
        if(Debug =="true"){log.Print("in GetQuestion error")}
    }
    defer rows.Close()

    ques := make([]*Question, 0)
    for rows.Next() {
        q := new(Question)
        err := rows.Scan(&q.Id,&q.Question,&q.Radio,&q.Required)

//          log.Printf("in GetQuestionId=%d,Question=%+s,rad=%d,req=%d\n",&q.Id,&q.Question,&q.Radio,&q.Required)
        if err != nil {
            return nil, err
        }
        ques = append(ques, q)
    }
    if err = rows.Err(); err != nil {
        return nil, err
    }
    return ques, nil
}
func DeleteQuestion (qid string ) (error) {
        if Db == nil {
          if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
          InitDB();
        }
        if(Debug =="true"){log.Printf("in DeleteQuestion qid=%s\n",qid)}

        // Execute Delete statement For question
      	res, err := Db.Exec("DELETE FROM questions WHERE ID=?",qid) // ? = placeholder
      	if err != nil {
          log.Printf("Error Deleting question %v\n",err)
          return err
      	}
        count, _ := res.RowsAffected()
        if(Debug =="true"){
            log.Printf("Rows Affected %d\n\n",count)
            log.Printf("Deleted question %s\n",qid)
        }
        if(count ==0){
          err =errors.New(fmt.Sprintf("%v~%s",err,"ERROR Could Not Find Row To Delete No Rows Deleted"))
        }
        return err

}
  func AddQuestion (question string,rad int,req int) (int,error) {
        // Prepare statement for inserting data
      if(Debug =="true"){log.Print("In AddQuestion Successfuly Connected to DB \n")}
      if Db == nil {
        if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
        InitDB();
      }

      IQ , err := Db.Query(`INSERT INTO questions
        (question, radio_button, required)
      VALUES (?,?,?)`,question,rad,req) // ? = placeholder
      if err != nil {
        panic(err.Error()) // proper error handling instead of panic in your app
      }
      defer IQ.Close()
      rows , err := DbR.Query(`SELECT id FROM questions
          WHERE question=? AND radio_button=?
          AND required=?`,question,rad,req) // ? = placeholder
      if err != nil {
        panic(err.Error()) // proper error handling instead of panic in your app
      }
      defer rows.Close() // Close the statement when we leave main() / the program terminates
      rows.Next()
      var id int
      err = rows.Scan(&id)
      if(Debug =="true"){log.Printf("Added Question %s with %d\n",question,id)}
      return id, err
  }
