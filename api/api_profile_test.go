package api
// handlers_test.go


import (
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/julienschmidt/httprouter"
    "fmt"
    "regexp"
    //"net/url"
    //"math/rand"
    //"time"
    "log"
    //"github.com/thevillage/villageplaning/api"
    "github.com/thevillage/villageplaning/core"
)

/*
  Handler Profile Tests
  // All endpoints for Profile
  router.GET("/profile/", api.HandleGetProfile)
  router.POST("/profile", api.HandlePostProfile)
  router.GET("/profile/", api.HandleGetProfile)

*/
/*PLACE HOLDER Function*/

func TestHandleGetProfile(t *testing.T) {
    // Get Valid Login Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandleRefreshLogin val=->%v<- session=\n->%s<-\n",val,token) }
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }
    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/profile",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()

    q.Add("Authorization", token)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    expected := regexp.MustCompile(`^\[({"Id"\:\d+,"Profile"\:"[\w\s-_]*"\}[,]*)+\]\s*$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }

    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}
func TestInvalidOldTokenHandleGetProfile(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/profile",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()

    q.Add("Authorization", token)

    req.URL.RawQuery = q.Encode()

    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusInternalServerError)
    }

    // Check the response body is what we expect.
    expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}
func TestInvalidTokenHandleGetProfile(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e06f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/profile",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()

    q.Add("Authorization", token)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusInternalServerError)
    }

    // Check the response body is what we expect.
    expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}

/*
    TEST HANDLES FOR POST

*/
func TestHandlePostProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestHandlePostProfile ") }
    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }

    profile := "TestProfile";

    if(Debug =="true"){fmt.Printf("In TestHandlePostProfile Using profile %s",profile) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/profile",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("new_profile",profile)
    q.Add("Authorization", token)


    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandlePostProfile  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    //{"First":"Michael","Last":"Luciano","Email":"xxee@gmail.com"}
    expected := regexp.MustCompile(`^\[({"Id"\:\d+,"Profile"\:"[\w\s-_]*"\},)+\{"Id"\:\d+,"Profile"\:"`+profile+`"\}\]\s*$`)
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

    if valid := validateProfileCreation(profile); valid != "Success"{
      t.Errorf("Profile Not Added Correctly->%s<-",
          valid)
    }
}
// Use Already Existing Profile
func TestInvalid_Profile_HandlePostProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalidEmailHandlePostProfile ") }


    // Get Valid Auth Token
    token := GetValidAuthToken()
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }

    profile := getOneProfile()

    if(Debug =="true"){fmt.Printf("In TestInvalid_Profile_HandlePostProfile Using profile %s",profile) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/profile",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("new_profile",profile)
    q.Add("Authorization", token)


    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandlePostProfile  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)


  // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }
    //{"First":"Michael","Last":"Luciano","Email":"eess@gmail.com"}
    expected := regexp.MustCompile(`^Bad Request\s*$`)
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

func TestInvalid_CSRF_HandlePostProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalid_CSRF_HandlePostProfile ") }
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }

    profile := "TestProfile";

    if(Debug =="true"){fmt.Printf("In TestInvalid_CSRF_HandlePostProfile Using profile %s",profile) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/profile",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("new_profile",profile)
    q.Add("Authorization", token)


    csrf :=`37671d58c1ed958a06357ed76014cb8caabeb4e8fded11deb630e5791d0f15a82d2d74594d1904eaab3471b779e8287d8173f2d3fa16d5f65e7fb7b7bcedd613c7b4121c9431c893aa9cd4baa49d99c63343dff658f3336e1480c1aab9262f15c9d4b16858f4fd3b2cc4552bf61e10`;
    if(Debug =="true"){fmt.Printf("In TestHandlePostProfile  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
    //csrf :=core.GetCSRFToken()

//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }
    //{"First":"Michael","Last":"Luciano","Email":"ssee@gmail.com"}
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
/*
    TEST HANDLES FOR DeleteProfile
*/
func TestHandleDeleteProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestHandleDeleteProfile") }


    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }

    profile := "TestProfile Del"
    _, cerr := core.PostProfile(profile)
    if(cerr != nil){
      if(Debug =="true"){fmt.Printf("In TestHandleDeleteProfile Profile NOt added %s\n",profile) }
      t.Fatal(cerr)
    }

    if(Debug =="true"){fmt.Printf("In TestHandleDeleteProfile Using profile %s",profile) }

    req, err := http.NewRequest("DELETE", "https://api.thecaringvillage.org/profile",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("del_profile",profile)
    q.Add("Authorization", token)


    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandleDeleteProfile  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleDeleteProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    //
    expected := regexp.MustCompile(`^\[(\{"Id"\:\d+,"Profile"\:"[\w\s-_]*"\}[,]*\]+\s*)$`)
    //Create String it should not have
    nexpected := regexp.MustCompile(`\{"Id"\:\d+,"Profile"\:"`+profile+`"\}`)

    if !expected.MatchString(rr.Body.String()) || nexpected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-\nNOT->%v<-\n",
            rr.Body.String(), expected,nexpected)
    }
    if(Debug =="true"){fmt.Printf("BODY=\n->%s<-\nEND\n\n",rr.Body.String())}
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}

// Use Already Existing Profile
func TestInvalid_Profile_HandleDeleteProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalidEmailHandleDeleteProfile ") }


    // Get Valid Auth Token
    token := GetValidAuthToken()
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }

    profile := "TestProfile Del2"
    // Don't Add Different Profile then one that exists
/*    _, cerr := core.PostProfile(profile)
    if(cerr != nil){
      if(Debug =="true"){fmt.Printf("In TestHandleDeleteProfile Profile NOt added %s\n",profile) }
      t.Fatal(cerr)
    }
*/
    if(Debug =="true"){fmt.Printf("In TestInvalid_Profile_HandleDeleteProfile Using profile %s",profile) }

    req, err := http.NewRequest("DELETE", "https://api.thecaringvillage.org/profile",nil)

    if(Debug =="true"){fmt.Printf("In TestHandleDeleteProfile Delete returned ERROR %v\n",err) }
    if err != nil {
        if(Debug =="true"){fmt.Printf("In TestHandleDeleteProfile Delete returned ERROR %v\n",err) }
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("del_profile",profile)
    q.Add("Authorization", token)


    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandleDeleteProfile  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleDeleteProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)


  // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }
    //{"First":"Michael","Last":"Luciano","Email":"seee@gmXXXXm"}
    expected := regexp.MustCompile(`^Bad Request\s*$`)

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

func TestInvalid_CSRF_HandleDeleteProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalid_CSRF_HandleDeleteProfile ") }
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }

    profile := "TestProfile";

    if(Debug =="true"){fmt.Printf("In TestInvalid_CSRF_HandleDeleteProfile Using profile %s",profile) }

    req, err := http.NewRequest("DELETE", "https://api.thecaringvillage.org/profile",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("del_profile",profile)
    q.Add("Authorization", token)


    csrf :=`37671d58c1ed958a06357ed76014cb8caabeb4e8fded11deb630e5791d0f15a82d2d74594d1904eaab3471b779e8287d8173f2d3fa16d5f65e7fb7b7bcedd613c7b4121c9431c893aa9cd4baa49d99c63343dff658f3336e1480c1aab9262f15c9d4b16858f4fd3b2cc4552bf61e10`;
    if(Debug =="true"){fmt.Printf("In TestHandleDeleteProfile  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleDeleteProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
    //csrf :=core.GetCSRFToken()

//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }
    //{"First":"Michael","Last":"Luciano","Email":"ssee@gmail.com"}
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


/*
  Function Used by  Tests to verify DB VALUES
  Also upon verification it removes all test values.
*/
func validateProfileCreation(profile string)(string){
  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  if(Debug =="true"){fmt.Printf("In validateProfileCreation ->%s<-\n",profile)}
  rows , err := core.DbR.Query(`SELECT id,profile
       FROM villagelibrary.profiles
       WHERE profile = ? `,profile) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Getting Profile %v",err)}
     //panic(err.Error()) // proper error handling instead of panic in your app
   return ""
  }
  defer rows.Close()
  id := "";
  prof := ""

  rows.Next()
  err = rows.Scan(&id,&prof)

  if(Debug =="true"){fmt.Printf("ID Recieved = %s \n",id)}

  if(profile != prof){
   return fmt.Sprintf("Profile Not Added Correcly ->%s<- for profile ->%s<-",id,prof)
  }


  rows, err = core.Db.Query("DELETE FROM profiles WHERE profile = ? ",prof) // ? = placeholder
  if err != nil {
    return fmt.Sprintf("Success in Adding\n Could Not Delete from profile, profile ->%s<-",prof)
  }
  defer rows.Close() // Close the statement when we leave main() / the program terminates
  // Fix Increment counter
  alt , err2 := core.Db.Query(`ALTER TABLE profiles AUTO_INCREMENT = 1`)
  if(Debug =="true"){fmt.Printf("profile ERR2=%s\n",err2)}
  defer alt.Close()


  return "Success"

}
/*
  Function Used To by Tests to get on current Profile
*/
func getOneProfile()(string){
  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  prof :=""
  rows , err := core.DbR.Query(`SELECT profile
       FROM villagelibrary.profiles
       LIMIT 1`) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Getting One Profile %v",err)}
     //panic(err.Error()) // proper error handling instead of panic in your app
   return prof
  }
  defer rows.Close()

  for rows.Next() {

      err := rows.Scan(&prof)
//       pf.Id=1
//       pf.Profile="Guess"

      if(Debug =="true"){
        log.Printf("in GetOneProfileId=%s\n",prof)
      }
      if err != nil {
        if(Debug =="true"){
          log.Printf("ERROR in GetOneProfileId=%v\n",err)
        }
        return ""
      }

  }

  return prof

}
