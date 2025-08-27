package core

import (
//    "fmt"
    "log"
//    "database/sql"
    _ "github.com/go-sql-driver/mysql"
)


  // Defaults
  type Organization struct {
      Id        int
      Name      string
      Email     string
      State     string
      City      string
      County    string
      Zip       string
      Address   string
      Phone     string
      WebAddress  string
  }
/*
  func GetOrganization () ([]*Organization, error) {
    sql := `SELECT q.*
    FROM organization q
    `
    rows, err := Db.Query(sql)

    if err != nil {
        return nil, err
        log.Print("in GetOrganization error")
    }
    defer rows.Close()

    ques := make([]*Organization, 0)
    for rows.Next() {
        q := new(Organization)
        err := rows.Scan(&q.Id,&q.Organization,&q.Radio,&q.Required)

//          log.Printf("in GetOrganizationId=%d,Organization=%+s,rad=%d,req=%d\n",&q.Id,&q.Organization,&q.Radio,&q.Required)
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

  func GetOrganizationProfile (pid string) ([]*Organization, error) {
      if err := Db.Ping(); err != nil {
          log.Panic(err)
      }

      sql := `SELECT q.*
      FROM organization q, organization_profile qp
      WHERE qp.profile_id=? and qp.organization_id=q.id
      `
      log.Printf("%s\nUsing %s",sql,pid)
      rows, err := Db.Query(sql,pid)

      if err != nil {
          return nil, err
          log.Print("in GetOrganization error")
      }
      defer rows.Close()

      ques := make([]*Organization, 0)
      for rows.Next() {
          q := new(Organization)
          err := rows.Scan(&q.Id,&q.Organization,&q.Radio,&q.Required)

//          log.Printf("in GetOrganizationId=%d,Organization=%+s,rad=%d,req=%d\n",&q.Id,&q.Organization,&q.Radio,&q.Required)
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
*/
  func AddOrganization (organization *Organization) (int,error) {

        // Prepare statement for inserting data
      if(Debug =="true"){
        log.Print("In AddOrganization Successfuly Connected to DB \n")
      }
      if Db == nil {
        if(Debug =="true"){log.Printf("in Update DB getKey Refreshing DbR")}
        InitDB();
      }
      _ , err := Db.Query(`INSERT INTO villagelibrary.organizations
  (name, email, state, city, zip, address, county, phone,url)
    VALUES (?,?,?,?,?,?,?,?,?)`,
      organization.Name,
      organization.Email,
      organization.State,
      organization.City,
      organization.Zip,
      organization.Address,
      organization.County,
      organization.Phone,
      organization.WebAddress) // ? = placeholder/ ? = placeholder

      if err != nil {
        if(Debug =="true"){log.Printf("ERROR in AddOrganization Insert %v\n",err)}
        return -1, err
      }

      rows , err := Db.Query(`SELECT id FROM organizations
          WHERE email=? `,organization.Email) // ? = placeholder
      if err != nil {
        if(Debug =="true"){log.Printf("ERROR in AddOrganization SELECT %v\n",err)}
      }
      defer rows.Close() // Close the statement when we leave main() / the program terminates
      rows.Next()
      var id int
      err = rows.Scan(&id)
      if(Debug =="true"){
        log.Printf("Added Organization %s with %d\n",organization.Email,id)
      }
      return id, err
  }

/*
  func Insert_organizationprofile (pid interface{} , qid interface{}) (error) {

      log.Printf("In organizationprofile pid=%s qid=%d\n",pid,qid)
      // Execute insert statement
    	rows, err := Db.Query(`INSERT INTO organization_profile
        (profile_id,organization_id) VALUES (?,?) `,pid,qid) // ? = placeholder
    	if err != nil {
    		panic(err.Error()) // proper error handling instead of panic in your app
    	}
    	defer rows.Close() // Close the statement when we leave main() / the program terminates


      //      ques, err := GetOrganization()
      //      return ques, nil
      return nil
  }


  func DeleteOrganization (qid string ) (error) {
      // Execute Delete statement For organization
    	rows, err := Db.Query("DELETE FROM organization WHERE ID=?",qid) // ? = placeholder
    	if err != nil {
    		panic(err.Error()) // proper error handling instead of panic in your app
    	}
    	defer rows.Close() // Close the statement when we leave main() / the program terminates
      return nil
  }

//
//    Delete organization from a particular profile
//
  func Delete_organizationprofile (pid string,qid string) (error) {
        // Prepare statement for inserting data
      log.Print("In organizationprofile\n")

      stmtIns, err := Db.Prepare(`DELETE FROM organization_profile
        WHERE profile_id=? AND organization_id=?;`)// ? = placeholder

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

      //      ques, err := GetOrganization()
      //      return ques, nil
      return nil
  }

  //
  //    Delete organization from all profiles
  //
    func DeleteOrganizationFromAllProfile (qid string) (error) {
          // Prepare statement for inserting data
        log.Print("In organizationprofile\n")

        stmtIns, err := Db.Prepare(`DELETE FROM organization_profile
          WHERE organization_id=?;`)// ? = placeholder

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

        //      ques, err := GetOrganization()
        //      return ques, nil
        return nil
    }
  */
