package api
// handlers_test.go


import (
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/julienschmidt/httprouter"
    "fmt"
    "regexp"
    "net/url"

    "strings"
    //"github.com/thevillage/villageplaning/api"
    "github.com/thevillage/villageplaning/core"
)

/*
  Handler Gender Tests
    // All endpoints for Gender
    router.GET("/gender", api.HandleGetGender)
    router.POST("/gender/:gender", api.HandlePostGender)
    router.DELETE("/gender/:gender_id", api.HandleDeleteGender)
*/
func TestHandleGetGender(t *testing.T){

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/gender",nil)
    if err != nil {
        t.Fatal(err)
        return
    }

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetGender(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    expected := regexp.MustCompile(`^\[({"Id":\d+,"Gender"\:"[\w\s-_]+"\},)*({"Id":\d+,"Gender"\:"[\w\s-_]+"\})\]\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }
}
func TestHandlePostGender(t *testing.T){

    base, err := url.Parse("https://api.thecaringvillage.org/gender/")
    if err != nil {
        t.Fatal(err)
    }
    testGender := "TestGender"
    base.Path += testGender
    if(Debug =="true"){fmt.Printf("testGender=%s\n",testGender)}


    str := base.String();

    req, err := http.NewRequest("POST", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.POST("/gender/:gender", HandlePostGender)

    router.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    expected := regexp.MustCompile(`^\[({"Id":\d+,"Gender"\:"[\w\s-_]+"\},)*({"Id":\d+,"Gender"\:"[\w\s-_]+"\})\]\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

    if valid := validateGender(testGender); valid != "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",
          valid)
    }
}
func TestInvalidHandlePostGender(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalidHandlePostGender Attempting to re-add Male") }

    base, err := url.Parse("https://api.thecaringvillage.org/gender/")
    if err != nil {
        t.Fatal(err)
    }
    testGender := "Male"
    base.Path += testGender
    if(Debug =="true"){fmt.Printf("testGender=%s\n",testGender)}


    str := base.String();

    req, err := http.NewRequest("POST", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.POST("/gender/:gender", HandlePostGender)

    router.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.  WANT FAILURE
    if status := rr.Code; status != 500 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 500)
    }
    // WANT FAILURE
    expected := regexp.MustCompile(`^Internal Server Error\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }
}
func TestHandleDeleteGender(t *testing.T){

    base, err := url.Parse("https://api.thecaringvillage.org/gender/")
    if err != nil {
        t.Fatal(err)
    }
    testGender := "TestGender2"
    base.Path += testGender;
    if(Debug =="true"){fmt.Printf("TestGender=%s\n",testGender)}

    if ! insertGender(testGender,"1") {
        t.Fatal("Failed Adding testGender",err)
    }

    str := base.String();

    req, err := http.NewRequest("DELETE", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.DELETE("/gender/:gender", HandleDeleteGender)

    router.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    // Ensure Proper Format and String Does Not Contain Deleted Gender
    expected := regexp.MustCompile(`^\[({"Id":\d+,"Gender"\:"[\w\s-_]+"\},)*({"Id":\d+,"Gender"\:"[\w\s-_]+"\})\]\s*$`)
    if !expected.MatchString(rr.Body.String()) || strings.Contains(rr.Body.String(),testGender) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

    if valid := validateGender(testGender); valid == "Success"{
      t.Errorf("Villager Not DELETED  Correctly->%s<-",
          valid)
    }
}
func TestInvalidHandleDeleteGender(t *testing.T){

    base, err := url.Parse("https://api.thecaringvillage.org/gender/")
    if err != nil {
        t.Fatal(err)
    }
    testGender := "TestGender3"
    base.Path += testGender;
    if(Debug =="true"){fmt.Printf("TestGender=%s\n",testGender)}

    str := base.String();

    req, err := http.NewRequest("DELETE", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.DELETE("/gender/:gender", HandleDeleteGender)

    router.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 500 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 500)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    // Ensure Proper Format and String Does Not Contain Deleted Gender
    expected := regexp.MustCompile(`^Internal Server Error\s*$`)
    if !expected.MatchString(rr.Body.String()) || strings.Contains(rr.Body.String(),testGender) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

    if valid := validateGender(testGender); valid == "Success"{
      t.Errorf("Villager Not DELETED  Correctly->%s<-",
          valid)
    }
}
/*
  Function Used by  TestHandlePostGender to verify DB VALUES
  Also upon verification it removes all test values.

*/
func validateGender(tgen string)(string){

  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  if(Debug =="true"){fmt.Printf("In validateGender\n")}
  rows , err := core.DbR.Query(`SELECT id,gender
       FROM villagelibrary.gender
       WHERE gender = ? `,tgen) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Getting Name %s",tgen)}
     //panic(err.Error()) // proper error handling instead of panic in your app
   return ""
  }
  defer rows.Close()
  id := "";
  gender := ""

  rows.Next()
  err = rows.Scan(&id,&gender)
  Name :=fmt.Sprintf("%s",gender)
  if(Debug =="true"){fmt.Printf("Names Recieved = %s \n",Name)}


  if(Name != tgen){
   return fmt.Sprintf("Gender Not Added Correcly ->%s<- for gender ->%s<-",id,tgen)
  }

  rows, err = core.Db.Query("DELETE FROM gender WHERE id = ? ",id) // ? = placeholder
  if err != nil {
    return fmt.Sprintf("Success in Gender\n Could Not Delete from gender, id ->%s<- gender = %s",id,tgen)
  }
  defer rows.Close() // Close the statement when we leave main() / the program terminates
  // Fix Increment counter
  alt , err2 := core.Db.Query(`ALTER TABLE gender AUTO_INCREMENT = 1`)
  if(Debug =="true"){fmt.Printf("ERR2=%s\n",err2)}
  defer alt.Close()

  return "Success"
}
/*
  Function Used by TestHandleDeleteGender to verify DB VALUES
  Also upon verification it removes all test values.
*/
func insertGender(tgen string,id string)(bool){

  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  if(Debug =="true"){fmt.Printf("In insertGender\n")}
  rows , err := core.DbR.Query(`INSERT INTO gender(id, gender)
       VALUES (?,? )`,id,tgen) // ? =

  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Adding %s",tgen)}
     //panic(err.Error()) // proper error handling instead of panic in your app
   return false
  }

  defer rows.Close()

  return true
}
