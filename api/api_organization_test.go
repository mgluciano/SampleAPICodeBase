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
    "math/rand"
    "time"

    //"github.com/thevillage/villageplaning/api"
    "github.com/thevillage/villageplaning/core"
)

/*
  Handler Organization Tests
  // All endpoints for Organization
  router.POST("/org", api.HandlePostOrganization)
  router.GET("/org/:org", api.HandleGetOrganization)

*/
/*PLACE HOLDER Function*/
func TestHandleGetOrganization(t *testing.T){
    value := "Test"
    if(Debug =="true"){fmt.Println("value=",value) }

    base, err := url.Parse("https://api.thecaringvillage.org/org/")
    if err != nil {
        t.Fatal(err)
    }
    base.Path += value
    str := base.String();
    if(Debug =="true"){fmt.Println("str=",str) }
    req, err := http.NewRequest("GET", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.GET("/org/:value", HandleGetOrganization)

    router.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    expected := regexp.MustCompile(`^hello, Test!\s*$`)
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
func TestHandlePostOrganization(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestHandlePostOrganization ") }
    s1 := rand.NewSource(time.Now().UnixNano())
    r1 := rand.New(s1)
    email := fmt.Sprintf("Test%d_%d@thecaringvillage.com",r1.Intn(100),r1.Intn(100));

    if(Debug =="true"){fmt.Printf("In TestHandlePostOrganization Using Email %s",email) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/org",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()

    q.Add("name", "OrgName")
    q.Add("url", "http://TestOrgName.com/")
    q.Add("email", email)
    q.Add("state", "State")
    q.Add("city", "city")
    q.Add("county", "county")
    q.Add("zip", "zip")
    q.Add("address", "1 Test Street, Suite Test")
    q.Add("phone", "4158675309")
    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandlePostOrganization  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostOrganization(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    expected := regexp.MustCompile(`^$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Printf("BODY=\n->%s<-\nEND\n\n",rr.Body.String())}
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

    if valid := validateOrganizationCreation(email); valid != "Success"{
      t.Errorf("Organization Not Added Correctly->%s<-",
          valid)
    }
}
func Test_InvalidEmail_HandlePostOrganization(t *testing.T){

    if(Debug =="true"){fmt.Println("In Test_InvalidEmail_HandlePostOrganization ") }


    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/org",nil)
    if err != nil {
        t.Fatal(err)
    }
    email := `m2gluciano06@gmail.com`  // one from the library
    q := req.URL.Query()
    q.Add("name", "OrgName")
    q.Add("url", "http://TestOrgName.com/")
    q.Add("email", email)
    q.Add("state", "State")
    q.Add("city", "city")
    q.Add("county", "county")
    q.Add("zip", "zip")
    q.Add("address", "1 Test Street, Suite Test")
    q.Add("phone", "4158675309")
    csrf :=core.GetCSRFToken()
//    csrf :=`37671d58c1ed958a06357ed76014cb8caabeb4e8fded11deb630e5791d0f15a82d2d74594d1904eaab3471b779e8287d8173f2d3fa16d5f65e7fb7b7bcedd613c7b4121c9431c893aa9cd4baa49d99c63343dff658f3336e1480c1aab9262f15c9d4b16858f4fd3b2cc4552bf61e10`;
    if(Debug =="true"){fmt.Printf("In Test_InvalidEmail_HandlePostOrganization  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostOrganization(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != 401 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 401)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    expected := regexp.MustCompile(`^$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Printf("BODY=\n->%s<-\nEND\n\n",rr.Body.String())}
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}
func Test_InvalidCSRF_HandlePostOrganization(t *testing.T){

    if(Debug =="true"){fmt.Println("In Test_InvalidCSRF_HandlePostOrganization ") }
    s1 := rand.NewSource(time.Now().UnixNano())
    r1 := rand.New(s1)
    email := fmt.Sprintf("Test%d_%d@thecaringvillage.com",r1.Intn(100),r1.Intn(100));


    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/org",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()

    q.Add("name", "OrgName")
    q.Add("url", "http://TestOrgName.com/")
    q.Add("email", email)
    q.Add("state", "State")
    q.Add("city", "city")
    q.Add("county", "county")
    q.Add("zip", "zip")
    q.Add("address", "1 Test Street, Suite Test")
    q.Add("phone", "4158675309")
    //csrf :=core.GetCSRFToken()
    csrf :=`37671d58c1ed958a06357ed76014cb8caabeb4e8fded11deb630e5791d0f15a82d2d74594d1904eaab3471b779e8287d8173f2d3fa16d5f65e7fb7b7bcedd613c7b4121c9431c893aa9cd4baa49d99c63343dff658f3336e1480c1aab9262f15c9d4b16858f4fd3b2cc4552bf61e10`;
    if(Debug =="true"){fmt.Printf("In Test_InvalidCSRF_HandlePostOrganization  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostOrganization(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != 500 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 500)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    expected := regexp.MustCompile(`^Internal Server Error\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Printf("BODY=\n->%s<-\nEND\n\n",rr.Body.String())}
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}
/*
  Function Used by  TestHandlePostOrganization to verify DB VALUES
  Also upon verification it removes all test values.

*/
func validateOrganizationCreation(email string)(string){
  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  if(Debug =="true"){fmt.Printf("In validateOrganizationCreation\n")}
  rows , err := core.DbR.Query(`SELECT name,url
       FROM villagelibrary.organizations
       WHERE email = ? `,email) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Getting Name")}
     //panic(err.Error()) // proper error handling instead of panic in your app
   return ""
  }
  defer rows.Close()
  name := "";
  url := ""

  rows.Next()
  err = rows.Scan(&name,&url)
  Name :=fmt.Sprintf("%s %s",name,url)
  if(Debug =="true"){fmt.Printf("Names Recieved = %s \n",Name)}

  if(Name != "OrgName http://TestOrgName.com/"){
   return fmt.Sprintf("Organization Not Added Correcly ->%s<- for email ->%s<-",Name,email)
  }

  rows, err = core.Db.Query("DELETE FROM organizations WHERE email = ? ",email) // ? = placeholder
  if err != nil {
    return fmt.Sprintf("Success in Adding\n Could Not Delete from organizations, email ->%s<-",email)
  }
  defer rows.Close() // Close the statement when we leave main() / the program terminates
  // Fix Increment counter
  alt , err2 := core.Db.Query(`ALTER TABLE organizations AUTO_INCREMENT = 1`)
  if(Debug =="true"){fmt.Printf("organizations ERR2=%s\n",err2)}
  defer alt.Close()


  return "Success"

}
