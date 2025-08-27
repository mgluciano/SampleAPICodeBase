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
    "math/rand"
    "time"

    //"github.com/thevillage/villageplaning/api"
    "github.com/thevillage/villageplaning/core"
)

/*
  Handler Villager Tests
  // All endpoints for Villager
  router.POST("/villager", api.HandlePostVillager)
  router.GET("/villager", api.HandleGetVillager)
  router.GET("/villagers/", api.HandleGetVillagers)
  router.POST("/update_villager", api.HandleUpdateVillager)
*/
/*PLACE HOLDER Function*/



func TestHandleGetVillagers(t *testing.T) {
    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }
    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/villagers",nil)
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
        HandleGetVillagers(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //expected := ``
    //if expected !=rr.Body.String() {
    expected := regexp.MustCompile(`^\[(\{"Id"\:\d+,"LastName"\:"[’\'\w\s-_]+","FirstName"\:"[’\'\w\s-_]+","Email"\:"[\w\s-_\@\.]+","Address"\:"[^"]*","State"\:"[\w\s-_]*","City"\:"[\w\s-_]*","County"\:"[\w\s-_]*","Zip"\:"[\w\s-_]*","Gender"\:\d*,"DOB"\:"[\d\s_\:-]*","Mobile"\:"[\w\s-_]*"\}[,]*)+]$`)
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
func TestInvalidOldTokenHandleGetVillagers(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/villagers",nil)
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
        HandleGetVillagers(w, r, httprouter.Params{})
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

func TestInvalidTokenHandleGetVillagers(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e06f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/villagers",nil)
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
        HandleGetVillagers(w, r, httprouter.Params{})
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

func TestHandleRegVillager(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestHandlePostVillager ") }
    s1 := rand.NewSource(time.Now().UnixNano())
    r1 := rand.New(s1)
    email := fmt.Sprintf("Test%d_%d@thecaringvillage.com",r1.Intn(100),r1.Intn(100));

    if(Debug =="true"){fmt.Printf("In TestHandleRegVillager Using Email %s",email) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/reg/villagers",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()


    q.Add("first", "FirstName")
    q.Add("last", "Tester")
    q.Add("email", email)
    q.Add("zip", "zip")
    q.Add("mobile", "Mobile")
    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandleRegVillager  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleRegVillager(w, r, httprouter.Params{})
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

    if valid := validateVillagerCreation(email); valid != "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",
          valid)
    }
}

func TestHandleGetVillager(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestHandleGetVillager ") }
    vid:="77"
    email :="TestMichael114@thecaringvillage.com";
    password :="sae207204"
    
    token,val := core.VillageLogin(email,password);
    if(Debug =="true"){fmt.Printf("In TestHandleGetVillager val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }

    if(Debug =="true"){fmt.Printf("In TestHandleGetVillager Using session vid %s",vid) }

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/villager",nil)
    if err != nil {
        t.Fatal(err)
    }

    q := req.URL.Query()
    q.Add("Authorization", token)
    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandleGetVillager csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetVillager(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"Id":77,"LastName":"Luciano2","FirstName":"Michael","Email":"TestMichael114@thecaringvillage.com","Address":"14 Farnum St, Appt 9","State":"State","City":"city","County":"county","Zip":"zip","Gender":8,"DOB":"2019-01-01","Mobile":"4156941614"}
    expected := regexp.MustCompile(`^\{"Id"\:`+vid+`,"LastName"\:"Luciano2","FirstName"\:"Michael","Email"\:"TestMichael114@thecaringvillage.com","Address"\:"[^"]*","State"\:"State","City"\:"city","County"\:"county","Zip"\:"zip","Gender"\:8,"DOB"\:"2019-01-01","Mobile"\:"4156941614"\}$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    //    if(Debug =="true"){fmt.Printf("BODY=\n->%s<-\nEND\n\n",rr.Body.String())}
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:

    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}


func TestHandleUpdateVillager(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestHandleUpdateVillager ") }
    s1 := rand.NewSource(time.Now().UnixNano())
    r1 := rand.New(s1)
//    token,val := core.VillageLogin(villager_email,villager_password);
    email :="TestMichael114@thecaringvillage.com";
    password :="sae207204"
    vid:="77"
    token,val := core.VillageLogin(email,password);
    if(Debug =="true"){fmt.Printf("In TestHandleUpdateVillager val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }

    if(Debug =="true"){fmt.Printf("In TestHandlePostVillager Using Email %s",email) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/update_villager",nil)
    if err != nil {
        t.Fatal(err)
    }

    q := req.URL.Query()
    q.Add("Authorization", token)
    q.Add("first", "Michael")
    q.Add("last", "Luciano2")
    q.Add("email", email)
    q.Add("state", "State")
    q.Add("city", "city")
    q.Add("county", "county")
    q.Add("zip", "zip")
    q.Add("gender", "8")
    q.Add("dob", "2019-01-01")
    q.Add("mobile", "4156941614")
    address := fmt.Sprintf("%d Farnum St, Appt %d",r1.Intn(100),r1.Intn(100));
    q.Add("address", address)

    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandleUpdateVillager csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleUpdateVillager(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"Id":77,"LastName":"Luciano2","FirstName":"Michael","Email":"TestMichael114@thecaringvillage.com","Address":"14 Farnum St, Appt 9","State":"State","City":"city","County":"county","Zip":"zip","Gender":8,"DOB":"2019-01-01","Mobile":"4156941614"}
    expected := regexp.MustCompile(`^\{"Id"\:`+vid+`,"LastName"\:"Luciano2","FirstName"\:"Michael","Email"\:"TestMichael114@thecaringvillage.com","Address"\:"`+address+`","State"\:"State","City"\:"city","County"\:"county","Zip"\:"zip","Gender"\:8,"DOB"\:"2019-01-01","Mobile"\:"4156941614"\}$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    //    if(Debug =="true"){fmt.Printf("BODY=\n->%s<-\nEND\n\n",rr.Body.String())}
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:

    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}

func TestHandlePostVillager(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestHandlePostVillager ") }
    s1 := rand.NewSource(time.Now().UnixNano())
    r1 := rand.New(s1)
    email := fmt.Sprintf("Test%d_%d@thecaringvillage.com",r1.Intn(100),r1.Intn(100));

    if(Debug =="true"){fmt.Printf("In TestHandlePostVillager Using Email %s",email) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/villagers",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()


    q.Add("first", "FirstName")
    q.Add("last", "Tester")
    q.Add("email", email)
    q.Add("address", "address")
    q.Add("state", "State")
    q.Add("city", "city")
    q.Add("county", "county")
    q.Add("zip", "zip")
    q.Add("gender", "8")
    q.Add("dob", "DateOfBirth")
    q.Add("mobile", "Mobile")
    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandlePostVillager  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVillager(w, r, httprouter.Params{})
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

    if valid := validateVillagerCreation(email); valid != "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",
          valid)
    }
}
/*
  Function Used by  TestHandlePostVillager to verify DB VALUES
  Also upon verification it removes all test values.

*/
func validateVillagerCreation(email string)(string){
  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  if(Debug =="true"){fmt.Printf("In validateVillagerCreation\n")}
  rows , err := core.DbR.Query(`SELECT first_name,last_name
       FROM villagelibrary.villager
       WHERE email = ? `,email) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Getting Name")}
     //panic(err.Error()) // proper error handling instead of panic in your app
   return ""
  }
  defer rows.Close()
  first := "";
  last := ""

  rows.Next()
  err = rows.Scan(&first,&last)
  Name :=fmt.Sprintf("%s %s",first,last)
  if(Debug =="true"){fmt.Printf("Names Recieved = %s \n",Name)}

  if(Name != "FirstName Tester"){
   return fmt.Sprintf("Villager Not Added Correcly ->%s<- for email ->%s<-",Name,email)
  }

  // Check Email Preference Table
  rows , err = core.DbR.Query(`SELECT email
       FROM villagelibrary.email_preferences
       WHERE email = ? `,email) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Getting Name")}
     //panic(err.Error()) // proper error handling instead of panic in your app
   return ""
  }
  defer rows.Close()

  rows.Next()
  err = rows.Scan(&email)
  Name =fmt.Sprintf("%s",email)
  if(Debug =="true"){fmt.Printf("Email Recieved = %s \n",Name)}

  if(Name != email){
   return fmt.Sprintf("email_preferences Not Added Correcly ->%s<- for email ->%s<-",Name,email)
  }

  rows, err = core.Db.Query("DELETE FROM villager WHERE email = ? ",email) // ? = placeholder
  if err != nil {
    return fmt.Sprintf("Success in Adding\n Could Not Delete from villager, email ->%s<-",email)
  }
  defer rows.Close() // Close the statement when we leave main() / the program terminates
  // Fix Increment counter
  alt , err2 := core.Db.Query(`ALTER TABLE villager AUTO_INCREMENT = 1`)
  if(Debug =="true"){fmt.Printf("villager ERR2=%s\n",err2)}
  defer alt.Close()


  rows, err = core.Db.Query("DELETE FROM email_preferences WHERE email = ? ",email) // ? = placeholder
  if err != nil {
    return fmt.Sprintf("Success in Adding\n Could Not Delete from email_preferences, email ->%s<-",email)
  }
  defer rows.Close() // Close the statement when we leave main() / the program terminates

  // Fix Increment counter
  alt , err2 = core.Db.Query(`ALTER TABLE email_preferences AUTO_INCREMENT = 1`)
  if(Debug =="true"){fmt.Printf("email_preferences ERR2=%s\n",err2)}
  defer alt.Close()


  return "Success"

}


func TestInvalid_Email_HandlePostVillager(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalidEmailHandlePostVillager ") }


    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/villagers",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()

    q.Add("first", "FirstName")
    q.Add("last", "Tester")
    q.Add("email", "JoeTester@thecaringvillage.com")
    q.Add("address", "address")
    q.Add("state", "State")
    q.Add("city", "city")
    q.Add("county", "county")
    q.Add("zip", "zip")
    q.Add("gender", "8")
    q.Add("dob", "2019-01-01")
    q.Add("mobile", "Mobile")
    csrf :=core.GetCSRFToken()
//    csrf :=`37671d58c1ed958a06357ed76014cb8caabeb4e8fded11deb630e5791d0f15a82d2d74594d1904eaab3471b779e8287d8173f2d3fa16d5f65e7fb7b7bcedd613c7b4121c9431c893aa9cd4baa49d99c63343dff658f3336e1480c1aab9262f15c9d4b16858f4fd3b2cc4552bf61e10`;
    if(Debug =="true"){fmt.Printf("In TestHandlePostVillager  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVillager(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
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
/*
func TestInvalid_CSRF_HandlePostVillager(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalidCSRFHandlePostVillager ") }

    s1 := rand.NewSource(time.Now().UnixNano())
    r1 := rand.New(s1)
    email := fmt.Sprintf("Test%d_%d@thecaringvillage.com",r1.Intn(100),r1.Intn(100));


    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/villagers",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()


    q.Add("first", "FirstName")
    q.Add("last", "Tester")
    q.Add("email", email)
    q.Add("state", "State")
    q.Add("city", "city")
    q.Add("county", "county")
    q.Add("zip", "zip")
    q.Add("gender", "8")
    q.Add("dob", "DateOfBirth")
    q.Add("mobile", "Mobile")
    //csrf :=core.GetCSRFToken()
    csrf :=`37671d58c1ed958a06357ed76014cb8caabeb4e8fded11deb630e5791d0f15a82d2d74594d1904eaab3471b779e8287d8173f2d3fa16d5f65e7fb7b7bcedd613c7b4121c9431c893aa9cd4baa49d99c63343dff658f3336e1480c1aab9262f15c9d4b16858f4fd3b2cc4552bf61e10`;
    if(Debug =="true"){fmt.Printf("In TestHandlePostVillager  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVillager(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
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
*/
