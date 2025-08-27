package core

import (
    "fmt"
    "log"
    //"errors"

    _ "github.com/go-sql-driver/mysql"

)


  func Insert_questionprofile (pid interface{} , qid interface{}) (error) {

      if(Debug =="true"){log.Printf("In questionprofile pid=%s qid=%d\n",pid,qid)}
      if Db == nil {
        if(Debug =="true"){log.Printf("in Update DB getKey Refreshing Db")}
        InitDB();
      }

      // Execute insert statement
    	rows, err := Db.Query(`INSERT INTO question_profile
        (profile_id,question_id) VALUES (?,?) `,pid,qid) // ? = placeholder
    	if err != nil {
    		panic(err.Error()) // proper error handling instead of panic in your app
    	}
    	defer rows.Close() // Close the statement when we leave main() / the program terminates


      //      ques, err := GetQuestion()
      //      return ques, nil
      return nil
  }

  func GetQuestionProfile (pid string) ([]*Question, error) {
        if DbR == nil {
          if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
          InitDB();
        }

        sql := `SELECT q.*
        FROM questions q, question_profile qp
        WHERE qp.profile_id=? and qp.question_id=q.id
          AND question NOT LIKE 'TESTTEST%'
        `
        if(Debug =="true"){log.Printf("%s\nUsing %s",sql,pid)}
        rows, err := DbR.Query(sql,pid)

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
//
//    Delete question from a particular profile
//
func Delete_questionprofile (pid string,qid string) (error) {
        // Prepare statement for inserting data
      if(Debug =="true"){log.Print("In questionprofile\n")}
      if Db == nil {
        if(Debug =="true"){fmt.Printf("in Update DB getKey Refreshing DbR")}

        InitDB();
      }

      stmtIns, err := Db.Prepare(`DELETE FROM question_profile
        WHERE profile_id=? AND question_id=?;`)// ? = placeholder

      if err != nil {
        panic(err.Error()) // proper error handling instead of panic in your app
      }
      defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

      // Execute insert statement
      _, err = stmtIns.Exec(pid,qid) // Insert passed string g
      if err != nil {
        panic(err.Error()) // proper error handling instead of panic in your app
        return  err
      }

      //      ques, err := GetQuestion()
      //      return ques, nil
      return nil
  }

  //
  //    Delete question from all profiles
  //
func DeleteQuestionFromAllProfile (qid string) (error) {
          // Prepare statement for inserting data
        if(Debug =="true"){log.Print("In questionprofile\n")}
        if Db == nil {
          if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
          InitDB();
        }

        stmtIns, err := Db.Prepare(`DELETE FROM question_profile
          WHERE question_id=?;`)// ? = placeholder

        if err != nil {
          panic(err.Error()) // proper error handling instead of panic in your app
        }
        defer stmtIns.Close() // Close the statement when we leave main() / the program terminates

        // Execute insert statement
        _, err = stmtIns.Exec(qid) // Insert passed string g
        if err != nil {
          panic(err.Error()) // proper error handling instead of panic in your app
          return  err
        }

        //      ques, err := GetQuestion()
        //      return ques, nil
        return nil
    }
