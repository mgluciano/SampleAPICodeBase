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
    "io/ioutil"
)

/*
  Handler Auth/Auth Tests
    // All endpoints for Auth
    router.POST("/auth", api.HandleAuth)
    router.POST("/reauth", api.HandleRefreshAuth)
    router.GET("/auth", api.HandleGetAuthStatus)

*/
func TestHandleAuth(t *testing.T) {
    // Create a request to pass to our handler. We don't have any query parameters for now, so we'll
    // pass 'nil' as the third parameter.

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/auth",nil)
    if err != nil {
        t.Fatal(err)
    }

    q := req.URL.Query()
    q.Add("password", auth_password)
    q.Add("email", auth_user)
    req.URL.RawQuery = q.Encode()

    if(Debug =="true"){fmt.Println(req.URL.String()) }


    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()
//    handler := api.HandleAuth
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleAuth(w, r, httprouter.Params{})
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
func Test_InvalidUserPermissions_HandleAuth(t *testing.T) {
    // Create a request to pass to our handler. We don't have any query parameters for now, so we'll
    // pass 'nil' as the third parameter.

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/auth",nil)
    if err != nil {
        t.Fatal(err)
    }

    q := req.URL.Query()
    q.Add("password", auth_password)
    q.Add("email", "mgluciano06@gmail.com")
    req.URL.RawQuery = q.Encode()

    if(Debug =="true"){fmt.Println(req.URL.String()) }


    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()
//    handler := api.HandleAuth
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleAuth(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != 500 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 500)
    }

    // Check the response body is what we expect.
    //expected := `{alive: true}`
    expected := regexp.MustCompile(`Internal Server Error\s+$`)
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
func TestInvalidPasswordHandleAuth(t *testing.T) {
    // Create a request to pass to our handler. We don't have any query parameters for now, so we'll
    // pass 'nil' as the third parameter.

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/auth",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("password", "3infiwn2")
    q.Add("email", auth_user)
    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()
//    handler := api.HandleAuth
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleAuth(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusInternalServerError {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusInternalServerError)

    }

    // Check the response body is what we expect.
    //expected := `{alive: true}`
    expected := regexp.MustCompile(`^\W*$`)
    if expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got %v want %v",
            rr.Body.String(), expected)

    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


}
func TestHandleGetAuthStatus(t *testing.T) {
    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }
    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/auth",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    req.Header.Add("Authorization", token)
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()
//    handler := api.HandleAuth
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetAuthStatus(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
//    expected := regexp.MustCompile(`^\w{40,}\w{10,}\s*\{"Id":5,"Email":"`+auth_user+`","Password":"[\*]{8}","Role"\:"\w+","VillagerID"\:\d+\}$`)
    expected := regexp.MustCompile(`^\{"Id"\:\d+,"Email"\:"`+auth_user+`","Password"\:"[\*]{8}","Role"\:"ADMIN","VillagerID"\:\d+\}$`)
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
func TestInvalidHandleGetAuthStatus(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/auth",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    req.Header.Add("Authorization", token)
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()
//    handler := api.HandleAuth
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetAuthStatus(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusInternalServerError {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusInternalServerError)
    }

    // Check the response body is what we expect.
    expected := `Internal Server Error
{"Id":-1,"Email":"InvalidTimeStamp","Password":"Expired","Role":"","VillagerID":0}`
    if expected !=rr.Body.String() {
        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}
func TestHandleRefreshAuth(t *testing.T) {
    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }
    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/reauth",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    req.Header.Add("Authorization", token)
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()
//    handler := api.HandleAuth
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleRefreshAuth(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    if(Debug=="true"){fmt.Println(rr.Body.String())}

    expected := regexp.MustCompile(`^\{"auth":"\w*","user":\{"Id":5,"Email":"`+auth_user+`","Password":"[\*]{8}","Role"\:"\w+","VillagerID"\:\d+\}\}$`)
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
func TestInvalidHandleRefreshAuth(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }
    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/reauth",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    req.Header.Add("Authorization", token)
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()
//    handler := api.HandleAuth
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleRefreshAuth(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusInternalServerError {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusInternalServerError)
    }

    // Check the response body is what we expect.
    if(Debug=="true"){fmt.Printf("->%s<-\n",rr.Body.String())}

    expected := regexp.MustCompile(`^Internal Server Error\s*$`)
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
func GetValidAuthToken() (string){

      apiUrl := "https://api.thecaringvillage.org"
      resource := "/auth"
      data := url.Values{}

      data.Add("password", auth_password)
      data.Add("email", auth_user)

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
