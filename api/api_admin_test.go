package api
// handlers_test.go


import (
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/julienschmidt/httprouter"
    "fmt"
    "regexp"

)

/*
  Handle Admin Tests
  router.GET("/admin/emailpref", api.HandleAdminEmailPref)

*/
/*PLACE HOLDER Function*/
func TestHandleAdminEmailPref(t *testing.T) {
    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }
//    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/admin/emailpref",nil)
    req, err := http.NewRequest("GET", "http://localhost:8080/admin/emailpref",nil)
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
        HandleAdminEmailPref(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    expected := regexp.MustCompile(`^\[({"Id"\:\d+,"Email"\:"[\w\s-_\@\.]+","Verified"\:"[\w\s-_]*","Opt_Out"\:"[\w\s-_]*","Login_TS"\:"[\w\s-_\:]*","Verified_TS"\:"[\w\s-_\:]*"\}[,]*)+\]$`)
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
func TestInvalidOldTokenHandleAdminEmailPref(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/admin/emailpref",nil)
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
        HandleAdminEmailPref(w, r, httprouter.Params{})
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

func TestInvalidTokenHandleAdminEmailPref(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e06f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/admin/emailpref",nil)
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
        HandleAdminEmailPref(w, r, httprouter.Params{})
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
