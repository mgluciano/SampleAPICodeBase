package api
// handlers_test.go


import (
  "testing"
  "fmt"

    "net/http"
    "net/http/httptest"
    "github.com/julienschmidt/httprouter"
    "regexp"
    "github.com/thevillage/villageplaning/core"
)


/*
  Test Village User Handles
    // All endpoints for Auth
    router.POST("/village-user", api.HandleLogin)

*/



func TestHandleCreateVillageUser(t *testing.T) {
    // Create a request to pass to our handler. We don't have any query parameters for now, so we'll
    // pass 'nil' as the third parameter.

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/village-user",nil)
    if err != nil {
        t.Fatal(err)
    }
    email :="JoeTester@thecaringvillage.com"
    pass :="Secu4R9A55W0rd"
    q := req.URL.Query()
    q.Add("password", pass)
    q.Add("email", email)
    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandleCreateVillageUser  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    if(Debug =="true"){fmt.Println(req.URL.String()) }


    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleCreateVillageUser(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //expected := `{alive: true}`
    expected := regexp.MustCompile(`^\{"Id":(\d+),"Email":"`+email+`","Password"\:"[\*]{9}","Role"\:"Villager","VillagerID"\:1\}\n\w*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }

    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateLoginCreation(email,pass); valid != "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",valid)
    }

}
func Test_InvalidUser_HandleCreateVillageUser(t *testing.T) {
    // Create a request to pass to our handler. We don't have any query parameters for now, so we'll
    // pass 'nil' as the third parameter.

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/village-user",nil)
    if err != nil {
        t.Fatal(err)
    }

    email :=auth_user
    pass :=auth_password
    q := req.URL.Query()
    q.Add("password", pass)
    q.Add("email", email)
    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandleCreateVillageUser  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    if(Debug =="true"){fmt.Println(req.URL.String()) }


    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleCreateVillageUser(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }

    // Check the response body is what we expect.
    //expected := `{alive: true}`
    expected := regexp.MustCompile(`^InvalidUser\s*\{"Id"\:(\d+),"Email"\:"`+email+`","Password"\:"[\*]{9}","Role"\:"","VillagerID"\:\d+\}\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }

    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateLoginCreation(email,pass); valid == "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",valid)
    }

}
/*
//COMMENTED OUT AS CSRF IS INVALID
func Test_InvalidCSRF_HandleCreateVillageUser(t *testing.T) {
    // Create a request to pass to our handler. We don't have any query parameters for now, so we'll
    // pass 'nil' as the third parameter.

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/village-user",nil)
    if err != nil {
        t.Fatal(err)
    }
    email :="JoeTester@thecaringvillage.com"
    pass :="Secu4R9A55W0rd"
    q := req.URL.Query()
    q.Add("password", pass)
    q.Add("email", email)
    csrf :=`37671d58c1ed958a06357ed76014cb8caabeb4e8fded11deb630e5791d0f15a82d2d74594d1904eaab3471b779e8287d8173f2d3fa16d5f65e7fb7b7bcedd613c7b4121c9431c893aa9cd4baa49d99c63343dff658f3336e1480c1aab9262f15c9d4b16858f4fd3b2cc4552bf61e10`;


    if(Debug =="true"){fmt.Printf("In TestHandleCreateVillageUser  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    if(Debug =="true"){fmt.Println(req.URL.String()) }


    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleCreateVillageUser(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }

    // Check the response body is what we expect.
    //expected := `{alive: true}`
    expected := regexp.MustCompile(`^$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }

    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateLoginCreation(email,pass); valid == "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",valid)
    }

}
*/
/*
  Handler Auth/Login Tests
    // All endpoints for Auth
    router.POST("/login", api.HandleLogin)
    router.GET("/login", api.HandleGetLoginStatus)
    router.POST("/reauth", api.HandleRefreshLogin)


*/
func TestHandleLogin(t *testing.T) {
    // Create a request to pass to our handler. We don't have any query parameters for now, so we'll
    // pass 'nil' as the third parameter.

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/login",nil)
    if err != nil {
        t.Fatal(err)
    }

    q := req.URL.Query()
    q.Add("password", villager_password)
    q.Add("email", villager_email)
    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestHandleLogin  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    if(Debug =="true"){fmt.Println(req.URL.String()) }


    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleLogin(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //expected := `{alive: true}`
    expected := regexp.MustCompile(`^\w{40,}$`)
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
func Test_InvalidUserPermissions_HandleLogin(t *testing.T) {
    // Create a request to pass to our handler. We don't have any query parameters for now, so we'll
    // pass 'nil' as the third parameter.

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/login",nil)
    if err != nil {
        t.Fatal(err)
    }

    q := req.URL.Query()
    q.Add("password", auth_password)
    q.Add("email", "michael@thecaringvillage.org")
    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In Test_InvalidUserPermissions_HandleLogin  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)
    req.URL.RawQuery = q.Encode()

    if(Debug =="true"){fmt.Println(req.URL.String()) }


    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleLogin(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }

    // Check the response body is what we expect.
    //expected := `{alive: true}`
    expected := regexp.MustCompile(`^Bad Request\s*$`)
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
func TestInvalidPasswordHandleLogin(t *testing.T) {
    // Create a request to pass to our handler. We don't have any query parameters for now, so we'll
    // pass 'nil' as the third parameter.

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/login",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("password", "3infiwn2")
    q.Add("email", auth_user)
    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestInvalidPasswordHandleLogin  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleLogin(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)

    }

    // Check the response body is what we expect.
    //expected := `{alive: true}`
    expected := regexp.MustCompile(`^Bad Request\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got ->%v<- want %v",
            rr.Body.String(), expected)

    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


}

func TestHandleGetLoginStatus(t *testing.T) {
    // Get Valid Auth Token
    session,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandleGetLoginStatus val=->%v<- session=\n->%s<-\n",val,session) }

    if (len(session) <1){
      t.Fatal("Failed Get Valid Auth session")
      return
    }
    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/login",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    req.Header.Add("Authorization", session)
    if(Debug =="true"){fmt.Printf("In TestHandleGetLoginStatus  token=\n->%s<-\n",session) }


    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetLoginStatus(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    expected := regexp.MustCompile(`^\{"Id"\:\d+,"Email"\:"`+villager_email+`","Password"\:"[\*]{8}","Role"\:"Villager","VillagerID"\:\d+\}$`)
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
func TestInvalidHandleGetLoginStatus(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/login",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    req.Header.Add("Authorization", token)
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetLoginStatus(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }

    // Check the response body is what we expect.
    /*expected := `Bad Request
        {"Id":-1,"Email":"InvalidTimeStamp","Password":"Expired","Role":"","VillagerID":0}`
    if expected !=rr.Body.String() {
    */
    expected := regexp.MustCompile(`^Bad Request\s*\{"Id"\:-1,"Email"\:"InvalidTimeStamp","Password"\:"Expired","Role"\:"","VillagerID"\:0\}$`)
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



func TestHandleRefreshLogin(t *testing.T) {
    // Get Valid Auth Token
    session,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandleRefreshLogin val=->%v<- session=\n->%s<-\n",val,session) }

    if (len(session) <1){
      t.Fatal("Failed Get Valid Login session")
      return
    }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/relogin",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    req.Header.Add("Authorization", session)
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleRefreshLogin(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    if(Debug=="true"){fmt.Println(rr.Body.String())}
    expected := regexp.MustCompile(`^\{"auth":"\w*","user":\{"Id"\:\d+,"Email":"`+villager_email+`","Password"\:"[\*]{8}","Role"\:"Villager","VillagerID"\:\d+\}\}$`)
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
func TestInvalidHandleRefreshLogin(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }
    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/relogin",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    req.Header.Add("Authorization", token)
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleRefreshLogin(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 400{
        t.Errorf("handler returned wrong status code: got %v want %v",
            status,400)
    }

    // Check the response body is what we expect.
    if(Debug=="true"){fmt.Printf("->%s<-\n",rr.Body.String())}

    expected := regexp.MustCompile(`^Bad Request\s*$`)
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


func TestHandleResetPassword(t *testing.T) {
    // Get Valid Auth Token
//    session,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandleResetPassword using email\n->%s<-\n",villager_email) }


    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/reset_password",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
//    q.Add("password", pass)
    q.Add("email", villager_email)
    csrf :=core.GetCSRFToken()

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    if(Debug =="true"){fmt.Println("IN TestHandleResetPassword-->",req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()
//    handler := api.HandleLogin
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleResetPassword(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    if(Debug=="true"){fmt.Println("BODY->",rr.Body.String(),"<-")}

    expected := regexp.MustCompile(`^Success$`)
    resp :=validateResetPasswordRecord(villager_email)
    if ! expected.MatchString(resp) {
        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            resp, expected)
    }

    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


}
func TestInvalidHandleResetPassword(t *testing.T) {
    // Get Valid Auth Token
//    session,val := core.VillageLogin(villager_email,villager_password);
  invalid_email :="joeTester2@thecaringvillage.com"
  if(Debug =="true"){fmt.Printf("In TestHandleResetPassword using email\n->%s<-\n",invalid_email) }

  req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/reset_password",nil)
  if err != nil {
      t.Fatal(err)
      return
  }
  req.Header.Add("email", invalid_email)
  if(Debug =="true"){fmt.Println(req.URL.String()) }

  // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
  rr := httptest.NewRecorder()
//    handler := api.HandleLogin
  handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      HandleResetPassword(w, r, httprouter.Params{})
  })
  handler.ServeHTTP(rr, req)

  // Check the status code is what we expect.
  if status := rr.Code; status != 400 {
      t.Errorf("handler returned wrong status code: got %v want %v",
          status, 400)
  }

  if(Debug=="true"){fmt.Println(rr.Body.String())}

  expected := regexp.MustCompile(`^Correct User Or Credentials Not Found Recieved ->id=0, uid=0<-\s+$`)
  resp :=validateResetPasswordRecord(invalid_email)
  if ! expected.MatchString(resp) {
    t.Errorf("handler returned unexpected body: got ->%s<<- want ->%v<-",
    resp, expected)
  }

  // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
  if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
      t.Errorf("content type header does not match: got %v want %v",
          ctype, "*")
  }


}
func validateResetPasswordRecord(email string)(string){
  if core.Db == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  query := fmt.Sprintf(`SELECT rup.id,rup.user_id
      FROM users u,reset_user_password rup
      WHERE u.email='%s' AND rup.user_id=u.id AND rup.reset_used=0
      ORDER by rup.timestamp DESC`,email)
  rows , err := core.DbR.Query(query)
  if err != nil {
    if(Debug =="true"){fmt.Printf("Error Validating reset_user_password  ERR=%v\n",err)}
    return "EmailNotFound"
  }
  defer rows.Close()
  id := 0
  uid := 0
  rows.Next()
  err = rows.Scan(&id,&uid)
  if (uid <=0 || id <=0){
    return fmt.Sprintf("Correct User Or Credentials Not Found Recieved ->id=%d, uid=%d<-\n",id,uid)
  }
  _, err = core.Db.Exec(`UPDATE reset_user_password SET email_sent=1, reset_used=1
    WHERE user_id = ? AND id = ? `,uid,id)
  if err != nil {
    return fmt.Sprintf("Success in reset\n Could Not prevent email ->u=%d, v=%d<-",uid,id)
  }
  return "Success"
}

/* HELPER FUNCTIONS */
//  Returns "Success" If a valid User and Credential is created for the password email and password
func validateLoginCreation(email string,pass string) (string){
    //message := ""
    if(Debug =="true"){fmt.Printf("aes key =%s\n",aes_Key)}
    if core.Db == nil {
      if(Debug =="true"){fmt.Printf("in Update Core DB")}
      core.InitDB();
    }

    if(Debug =="true"){fmt.Printf("In validateLoginCreation\n")}
    query := fmt.Sprintf(`SELECT u.id, v.id
        FROM users u,credentials c, villager v
        WHERE u.email=v.email and u.id=c.user_id and c.villager_id=v.id AND c.role='Villager'
	         AND u.email = '%s' AND u.password = hex(aes_encrypt('%s', '%s'))`,email, pass,aes_Key)
    rows , err := core.DbR.Query(query)
    if err != nil {
      if(Debug =="true"){fmt.Printf("Error Validating User Name ERR=%v\n",err)}
      return fmt.Sprintf("%v",err)
    }
    defer rows.Close()
    uid := 0
    vid := 0
    rows.Next()
    err = rows.Scan(&uid,&vid)
    if (uid <=0 || vid <=0){
      return fmt.Sprintf("Correct User Or Credentials Not Found Recieved ->uid=%d, vid=%d<-\n",uid,vid)
    }

    if(Debug =="true"){fmt.Printf("User Id Found %d \nVillager ID Found %d\n",uid,vid)}


    _, err = core.Db.Exec(`DELETE FROM credentials
      WHERE user_id = ? AND villager_id = ? AND role = 'Villager' `,uid,vid)
    if err != nil {
      return fmt.Sprintf("Success in Adding\n Could Not Delete from credentials, credentials ->u=%d, v=%d<-",uid,vid)
    }
    //defer rows.Close() // Close the statement when we leave main() / the program terminates
    // Fix Increment counter
    _ , err2 := core.Db.Exec(`ALTER TABLE credentials AUTO_INCREMENT = 1`)
    if(Debug =="true"){fmt.Printf("Finished Removing Credentials ERR2=%v\n",err2)}


    _, err = core.Db.Exec(`DELETE FROM users WHERE id = ? `,uid)
    if err != nil {
      return fmt.Sprintf("Success in Adding\n Could Not Delete from users, user ->%d<-",uid)
    }
    //defer rows.Close() // Close the statement when we leave main() / the program terminates
    // Fix Increment counter
    _ , err2 = core.Db.Exec(`ALTER TABLE users AUTO_INCREMENT = 1`)
    if(Debug =="true"){fmt.Printf("Finished Deleting Users ERR2=%v\n",err2)}

    return "Success"
}/*
func GetValidLoginToken() (string){

      apiUrl := "https://api.thecaringvillage.org"
      resource := "/login"
      data := url.Values{}

      data.Add("password", villager_password)
      data.Add("email", villager_email)

      u, _ := url.ParseRequestURI(apiUrl)
      u.Path = resource
      u.RawQuery = data.Encode()
      //Encode URL like ... "https://api.thecaringvillage.org/auth?password=foo&email=bar"
      urlStr := fmt.Sprintf("%v", u)

      client := &http.Client{}
      r, _ := http.NewRequest("POST", urlStr, nil)
      r.Header.Add("Content-Type", "application/x-www-form-urlencoded")

      resp, _ := client.Do(r)
      defer resp.Body.Close()
      if(Debug =="true"){fmt.Println("\nHERE->",resp.Status)}

      if (resp.Status!="200 OK"){
        return ""
      }
      body, err := ioutil.ReadAll(resp.Body)
      if (err!=nil){
        return ""
      }

      if(Debug =="true"){fmt.Println(string(body))}

      // Get a valid Auth Token from Body of Return
      token := string(body);
      return token
}
*/
