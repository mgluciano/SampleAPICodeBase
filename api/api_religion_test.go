package api
// handlers_test.go


import (
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/julienschmidt/httprouter"
    "fmt"
    "regexp"
    "github.com/thevillage/villageplaning/core"
)

/*
  Handler Race & Ethnicity Tests
    //
      router.GET("/religion", api.HandleGetReligion)
      router.GET("/villager/religion", api.HandleGetVillagersReligion)
      router.POST("/villager/religion", api.HandlePostVillagersReligion)
*/
//
func TestHandleGetReligion(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In email password val=->%s<- session=\n->%s<-\n",villager_email,villager_password) }
    if(Debug =="true"){fmt.Printf("In TestHandleGetReligion val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/religion",nil)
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
        HandleGetReligion(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^\[(\{"Id"\:\d+,"Religion"\:"[^"]*"\}[,]*)+\]\s*$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}
func TestInvalid_OldSession_HandleGetReligion(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/religion",nil)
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
        HandleGetReligion(w, r, httprouter.Params{})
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
func TestInvalid_BadSession_HandleGetReligion(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e06f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/religion",nil)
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
        HandleGetReligion(w, r, httprouter.Params{})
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

// Tests for HandleGetVillagersReligion
func TestHandleGetVillagersReligion(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandleGetVillagersReligion val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/villager/religion",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    q.Add("villager_id", "75") 

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetVillagersReligion(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^\[(\{"Id"\:\d+,"Religion"\:"[^"]*"\}[,]*)+\]\s*$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

}
func Test_UsingSession_HandleGetVillagersReligion(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandleGetVillagersReligion val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/villager/religion",nil)
    if err != nil {
        t.Fatal(err)
        return
    }

    re_id :="3"
    vid :="3"
    q := req.URL.Query()
    q.Add("Authorization", token)
    core.AddVillagersReligion (re_id,vid)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetVillagersReligion(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^\[(\{"Id"\:\d+,"Religion"\:"[^"]*"\}[,]*)+\]\s*$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateVillagerReligion(re_id,vid); valid != "Success"{
      t.Errorf("Test Villager Not Deleted Correctly->%s<-",valid)
    }
}
func TestInvalid_OldSession_HandleGetVillagersReligion(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/religion",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    q.Add("villager_id", "1")

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetVillagersReligion(w, r, httprouter.Params{})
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
func TestInvalid_BadSession_HandleGetVillagersReligion(t *testing.T) {
    // Set InValid Auth Token
    token := "bd0b9d447513e52499e06f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("GET", "https://api.thecaringvillage.org/religion",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    q.Add("villager_id", "1")

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleGetVillagersReligion(w, r, httprouter.Params{})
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

func TestHandlePostVillagersReligion(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In TestHandlePostVillagersReligion val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/villager/religion",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    re_id :="3"
    vid :="1"
    q.Add("villager_id", vid)
    q.Add("re_id",re_id)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVillagersReligion(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateVillagerReligion(re_id,vid); valid != "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",valid)
    }
}
// Tests for HandlePostVillagersReligion
func Test_UsingSession_HandlePostVillagersReligion(t *testing.T) {
    // Get Valid Auth Token
    token,val := core.VillageLogin(villager_email,villager_password);
    if(Debug =="true"){fmt.Printf("In Test_UsingSession_HandlePostVillagersReligion val=->%v<- session=\n->%s<-\n",val,token) }

    if (len(token) <1 || !val){
      t.Fatalf("Failed Get Valid Login Token val=%v, ses=%s",val,token)
      return
    }
    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/villager/religion",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    re_id :="3"
    vid :="3"
//    q.Add("villager_id", vid)
    q.Add("re_id",re_id)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVillagersReligion(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)

    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    // Check the response body is what we expect.
    //{"Id":9,"Question":"Age of youth that I'm comfortable helping (select all that apply):","Radio":0,"Required":1}
    expected := regexp.MustCompile(`^$`)
    if !expected.MatchString(rr.Body.String()) {

        t.Errorf("handler returned unexpected body: got ->%v<- want ->%v<-",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Println(rr.Body.String()) }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }


    if valid := validateVillagerReligion(re_id,vid); valid != "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",valid)
    }
}
func TestInvalid_OldSession_HandlePostVillagersReligion(t *testing.T) {
    // Set Old Token

    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
    //if(Debug =="true"){fmt.Printf("In TestHandlePostVillagersReligion val=->%v<- session=\n->%s<-\n",val,token) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/villager/religion",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    re_id :="3"
    vid :="1"
    q.Add("villager_id", vid)
    q.Add("re_id",re_id)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVillagersReligion(w, r, httprouter.Params{})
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


    if valid := validateVillagerReligion(re_id,vid); valid != "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",valid)
    }
}
func TestInvalid_BadSession_HandlePostVillagersReligion(t *testing.T) {

  // Set InValid Auth Token
  token := "bd0b9d447513e52499e06f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/villager/religion",nil)
    if err != nil {
        t.Fatal(err)
        return
    }
    q := req.URL.Query()
    q.Add("Authorization", token)
    re_id :="3"
    vid :="3"
    q.Add("villager_id", vid)
    q.Add("re_id",re_id)

    req.URL.RawQuery = q.Encode()
    if(Debug =="true"){fmt.Println(req.URL.String()) }

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandlePostVillagersReligion(w, r, httprouter.Params{})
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


    if valid := validateVillagerReligion(re_id,vid); valid != "Success"{
      t.Errorf("Villager Not Added Correctly->%s<-",valid)
    }
}

// Helper Functions
func validateVillagerReligion(re_id string,v_id string)(string){
  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }

  if(Debug =="true"){fmt.Printf("In validateVillagerReligion ->r=%s, v=%s<-\n",re_id,v_id)}

  rows , err := core.DbR.Query(`SELECT religion_id,villager_id
       FROM villagelibrary.villager_religion
       WHERE religion_id=? AND villager_id=?`,re_id,v_id) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Finding New villager_religion %v",err)}
   return "Error Finding New villager_religion"
  }
  defer rows.Close()
  rid := "";
  vid := ""

  rows.Next()
  err = rows.Scan(&rid,&vid)

  if(Debug =="true"){fmt.Printf("IDs Recieved = r=%s,v=%s \n",rid,vid)}

  _, err = core.Db.Exec(`DELETE FROM villager_religion
    WHERE religion_id=? AND villager_id=?`,re_id,v_id) // ? = placeholder
  if err != nil {
    return fmt.Sprintf(`Success in Adding
      Could Not Delete from religion_id,->r=%s, v=%s<-`,re_id,v_id)
  }


  return "Success"
}

/*

//    TEST HANDLES FOR POST

func TestHandleAddQuestionWithProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In HandleAddQuestionWithProfile ") }
    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
      return
    }
    // REQUIRED TO START WITH TESTTEST to ensure it's not grabbed by GET REQUEST
    question := "TESTTEST This is a Test Question";
    radio := "0"
    required := "1"


    if(Debug =="true"){fmt.Printf("In HandleAddQuestionWithProfile Using question %s",question) }

    req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/question/profile",nil)
    if err != nil {
          t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("question",question)
    q.Add("radio",radio)
    q.Add("required",required)
    q.Add("Authorization", token)


    csrf :=core.GetCSRFToken()
    q.Add("csrftoken", csrf)

    if(Debug =="true"){fmt.Printf("In HandleAddQuestionWithProfile  csrf=\n->%s<-\n",csrf) }

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleAddQuestionWithProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    expected := regexp.MustCompile(`^\d+$`)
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

    if valid := validateQuestionProfileCreation(question); valid != "Success"{
      t.Errorf("Question Not Added Correctly->%s<-",
          valid)
    }
}
func TestInvalid_Session_HandleAddQuestionWithProfile(t *testing.T){
  // REQUIRED TO START WITH TESTTEST to ensure it's not grabbed by GET REQUEST
  question := "TESTTEST This is a Test Question";
  radio := "0"
  required := "1"

  if(Debug =="true"){fmt.Println("In TestInvalid_CSRF_HandleAddQuestionWithProfile ") }
  // Set InValid Auth Token
  token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"

  if (len(token) <1){
    t.Fatal("Failed Get Valid Auth Token")
    return
  }
  req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/question/profile",nil)
  if err != nil {
        t.Fatal(err)
  }
  q := req.URL.Query()
  q.Add("question",question)
  q.Add("radio",radio)
  q.Add("required",required)
  q.Add("Authorization", token)

  csrf :=core.GetCSRFToken()
  if(Debug =="true"){fmt.Printf("In HandleAddQuestionWithProfile  csrf=\n->%s<-\n",csrf) }

  q.Add("csrftoken", csrf)

  req.URL.RawQuery = q.Encode()

  // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

  rr := httptest.NewRecorder()

  handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      HandleAddQuestionWithProfile(w, r, httprouter.Params{})
  })
  handler.ServeHTTP(rr, req)
  //csrf :=core.GetCSRFToken()

//    router.ServeHTTP(rr, req)
  // Check the status code is what we expect.
  if status := rr.Code; status != 400 {
      t.Errorf("handler returned wrong status code: got %v want %v",
          status, 400)
  }
  //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
  expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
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
func TestInvalid_CSRF_HandleAddQuestionWithProfile(t *testing.T){
  // REQUIRED TO START WITH TESTTEST to ensure it's not grabbed by GET REQUEST
  // Get Valid Auth Token
  token := GetValidAuthToken();
  if (len(token) <1){
    t.Fatal("Failed Get Valid Auth Token")
    return
  }
  // REQUIRED TO START WITH TESTTEST to ensure it's not grabbed by GET REQUEST
  question := "TESTTEST This is a Test Question";
  radio := "0"
  required := "1"


  if(Debug =="true"){fmt.Printf("In TestInvalid_CSRF_HandleAddQuestionWithProfile Using question %s",question) }

  req, err := http.NewRequest("POST", "https://api.thecaringvillage.org/question/profile",nil)
  if err != nil {
        t.Fatal(err)
  }
  q := req.URL.Query()
  q.Add("question",question)
  q.Add("radio",radio)
  q.Add("required",required)
  q.Add("Authorization", token)

  csrf :=`37671d58c1ed958a06357ed76014cb8caabeb4e8fded11deb630e5791d0f15a82d2d74594d1904eaab3471b779e8287d8173f2d3fa16d5f65e7fb7b7bcedd613c7b4121c9431c893aa9cd4baa49d99c63343dff658f3336e1480c1aab9262f15c9d4b16858f4fd3b2cc4552bf61e10`;
  if(Debug =="true"){fmt.Printf("In TestInvalid_CSRF_HandleAddQuestionWithProfile  csrf=\n->%s<-\n",csrf) }

  q.Add("csrftoken", csrf)

  req.URL.RawQuery = q.Encode()

  // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

  rr := httptest.NewRecorder()

  handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      HandleAddQuestionWithProfile(w, r, httprouter.Params{})
  })
  handler.ServeHTTP(rr, req)
  //csrf :=core.GetCSRFToken()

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


//    TEST HANDLES FOR DeleteQuestion
func TestHandleDeleteQuestionProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In HandleDeleteQuestionProfile") }


    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
    }
    question := "TESTTEST DEL 1 This is a Test Question";
    radio := 0
    required := 1


    id, cerr := core.AddQuestion(question,radio,required)
    if(cerr != nil){
      if(Debug =="true"){fmt.Printf("In HandleDeleteQuestionProfile Question NOt added %s\n",question) }
      t.Fatal(cerr)
    }

    if(Debug =="true"){fmt.Printf("In HandleDeleteQuestionProfile Using question %s, ID=%d\n",question,id) }

    req, err := http.NewRequest("DELETE", "https://api.thecaringvillage.org/question/profile",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("questionID",fmt.Sprintf("%d",id))
    q.Add("Authorization", token)


    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In HandleDeleteQuestionProfile  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleDeleteQuestionProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }

    //
    expected := regexp.MustCompile(`^$`)
    //Create String it should not have
    //nexpected := regexp.MustCompile(`\{"Id"\:\d+,"Question"\:"`+question+`"\}`)

    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-\n",
            rr.Body.String(), expected)
    }
    if(Debug =="true"){fmt.Printf("BODY=\n->%s<-\nEND\n\n",rr.Body.String())}
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }
    if (validateQuestionProfileCreation(question) =="Success"){
      t.Errorf("Handler did not Delete Question Still Existed\n->%s<- \n",question)
    }

}

// Use  Invalid Question ID
func TestInvalid_Question_HandleDeleteQuestionProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalid_Question_HandleDeleteQuestionProfile ") }

    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
    }

    req, err := http.NewRequest("DELETE", "https://api.thecaringvillage.org/question/profile",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("questionID","-2")
    q.Add("Authorization", token)


    csrf :=core.GetCSRFToken()

    if(Debug =="true"){fmt.Printf("In TestInvalid_Question_HandleDeleteQuestionProfile  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()
    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleDeleteQuestionProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)


  // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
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
func TestInvalid_CSRF_HandleDeleteQuestionProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalid_CSRF_HandleDeleteQuestionProfile ") }

    // Get Valid Auth Token
    token := GetValidAuthToken();
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
    }
    question := "TESTTEST DEL CSRF This is a Test Question";
    radio := 0
    required := 1


    id, cerr := core.AddQuestion(question,radio,required)
    if(cerr != nil){
      if(Debug =="true"){fmt.Printf("In TestHandleDeleteQuestionProfile Question NOt added %s\n",question) }
      t.Fatal(cerr)
    }

    if(Debug =="true"){fmt.Printf("In HandleDeleteQuestionProfileUsing question %s, ID=%d\n",question,id) }

    req, err := http.NewRequest("DELETE", "https://api.thecaringvillage.org/question/profile",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("questionID",fmt.Sprintf("%d",id))
    q.Add("Authorization", token)


    csrf :=`37671d58c1ed958a06357ed76014cb8caabeb4e8fded11deb630e5791d0f15a82d2d74594d1904eaab3471b779e8287d8173f2d3fa16d5f65e7fb7b7bcedd613c7b4121c9431c893aa9cd4baa49d99c63343dff658f3336e1480c1aab9262f15c9d4b16858f4fd3b2cc4552bf61e10`;
    if(Debug =="true"){fmt.Printf("In HandleDeleteQuestionProfile csrf=\n->%s<-\n",csrf) }

    if(Debug =="true"){fmt.Printf("In TestInvalid_CSRF_HandleDeleteQuestionProfile csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleDeleteQuestionProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
    //csrf :=core.GetCSRFToken()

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
    if(!(validateQuestionProfileCreation(question) == "Success")){
      t.Errorf("Question was Deleted With Invalid CSRF %s\n",question)
    }
}
func TestInvalid_Session_HandleDeleteQuestionProfile(t *testing.T){

    if(Debug =="true"){fmt.Println("In TestInvalid_CSRF_HandleDeleteQuestionProfile ") }

    // Get InValid Auth Token
    token := "bd0b9d447513e52499e007efc946f326945b50d4f5bfc16d5d7e97b4cf410293d86cacf566b76d4ba8af93"
    if (len(token) <1){
      t.Fatal("Failed Get Valid Auth Token")
    }
    question := "TESTTEST DEL Invalid SES This is a Test Question";
    radio := 0
    required := 1


    id, cerr := core.AddQuestion(question,radio,required)
    if(cerr != nil){
      if(Debug =="true"){fmt.Printf("In TestInvalid_Session_HandleDeleteQuestionProfile Question NOt added %s\n",question) }
      t.Fatal(cerr)
    }

    if(Debug =="true"){fmt.Printf("In TestInvalid_Session_HandleDeleteQuestionProfile Using question %s, ID=%d\n",question,id) }

    req, err := http.NewRequest("DELETE", "https://api.thecaringvillage.org/question/profile",nil)
    if err != nil {
        t.Fatal(err)
    }
    q := req.URL.Query()
    q.Add("questionID",fmt.Sprintf("%d",id))
    q.Add("Authorization", token)


    csrf :=core.GetCSRFToken()
    if(Debug =="true"){fmt.Printf("In TestInvalid_Session_HandleDeleteQuestionProfile  csrf=\n->%s<-\n",csrf) }

    q.Add("csrftoken", csrf)

    req.URL.RawQuery = q.Encode()

    // We create a ResponseRecorder (which satisfies http.ResponseWriter) to record the response.

    rr := httptest.NewRecorder()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        HandleDeleteQuestionProfile(w, r, httprouter.Params{})
    })
    handler.ServeHTTP(rr, req)
    //csrf :=core.GetCSRFToken()

//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != 400 {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, 400)
    }
    //{"First":"Michael","Last":"Luciano","Email":"mgluciano06@gmail.com"}
    expected := regexp.MustCompile(`^INVALID SESSION\s*$`)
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
    if(!(validateQuestionProfileCreation(question) == "Success")){
      t.Errorf("Question was Deleted With Invalid CSRF %s\n",question)
    }


}


//  Function Used by  Tests to verify DB VALUES
//  Also upon verification it removes all test values.
func validateQuestionProfileCreation(question string)(string){
  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  if(Debug =="true"){fmt.Printf("In validateQuestionProfileCreation ->%s<-\n",question)}
  rows , err := core.DbR.Query(`SELECT id,question
       FROM villagelibrary.questions
       WHERE question = ? `,question) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Getting Question %v",err)}
     //panic(err.Error()) // proper error handling instead of panic in your app
   return ""
  }
  defer rows.Close()
  id := "";
  ques := ""

  rows.Next()
  err = rows.Scan(&id,&ques)

  if(Debug =="true"){fmt.Printf("ID Recieved = %s \n",id)}

  if(question != ques){
   return fmt.Sprintf("Question Not Added Correcly ->%s<- for question ->%s<-",id,ques)
  }


  _, err = core.Db.Exec("DELETE FROM questions WHERE question = ? ",ques) // ? = placeholder
  if err != nil {
    return fmt.Sprintf("Success in Adding\n Could Not Delete from question, question ->%s<-",ques)
  }
  //defer rows.Close() // Close the statement when we leave main() / the program terminates
  // Fix Increment counter
  _ , err2 := core.Db.Exec(`ALTER TABLE questions AUTO_INCREMENT = 1`)
  if(Debug =="true"){fmt.Printf("question ERR2=%v\n",err2)}
  //defer alt.Close()


  return "Success"

}
*/
