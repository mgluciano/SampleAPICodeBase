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

    //"github.com/thevillage/villageplaning/api"
    "github.com/thevillage/villageplaning/core"
)
/*
  Handler Email Tests
    router.GET("/email/:token", api.HandleEmailValidate)
    router.DELETE("/email/:token", api.HandleOptOutEmail)
*/
func TestHandleEmailValidate(t *testing.T){
    Name, token := core.GetVillagerNameToken(auth_user)
    if(Debug =="true"){fmt.Println("Token=",token," Name=",Name) }

    base, err := url.Parse("https://api.thecaringvillage.org/email/")
    if err != nil {
        t.Fatal(err)
    }
    base.Path += token
    str := base.String();

    req, err := http.NewRequest("GET", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.GET("/email/:token", HandleEmailValidate)

    router.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"`+auth_user+`"}
    expected := regexp.MustCompile(`^\{"First"\:"Michael","Last"\:"Luciano","Email"\:"`+auth_user+`"\}\s*$`)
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
func Test_InvalidOld_HandleEmailValidate(t *testing.T){

    token :="154437649e257f8dc440597e7056ca7be9dc6db79c2dc98f4c2d0b09ed227fab4b5762ffebb9b79a73a3d93c0cab20617b35ce31d74d1dacfec53996e5f461182d1f790bd82c298f3631ef7371e3"
    if(Debug =="true"){fmt.Println("Token=",token) }

    base, err := url.Parse("https://api.thecaringvillage.org/email/")
    if err != nil {
        t.Fatal(err)
    }
    base.Path += token
    str := base.String();

    req, err := http.NewRequest("GET", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.GET("/email/:token", HandleEmailValidate)

    router.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"`+auth_user+`"}
    expected := regexp.MustCompile(`^\{"First"\:"Invalid","Last"\:"Token","Email"\:"InvalidToken"\}\s*$`)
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
func Test_InvalidJunkToken_HandleEmailValidate(t *testing.T){
    //Name, token := core.GetVillagerName(auth_user)
    token :="154437649e257f8dc440597e7056ca7d0b09ed227fab4b5762ffebb9b79a73a3d93c0cab20617b35ce31d74d1dacfec53996e5f461182d1f790bd82c298f3631ef7371e3"
    if(Debug =="true"){fmt.Println("Token=",token) }

    base, err := url.Parse("https://api.thecaringvillage.org/email/")
    if err != nil {
        t.Fatal(err)
    }
    base.Path += token
    str := base.String();

    req, err := http.NewRequest("GET", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.GET("/email/:token", HandleEmailValidate)

    router.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"`+auth_user+`"}
    expected := regexp.MustCompile(`^\{"First"\:"Invalid","Last"\:"Token","Email"\:"InvalidToken"\}\s*$`)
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

func TestHandleOptOutEmail(t *testing.T){
    Name, token := core.GetVillagerNameToken(auth_user)
    if(Debug =="true"){fmt.Println("Token=",token," Name=",Name) }

    base, err := url.Parse("https://api.thecaringvillage.org/email/")
    if err != nil {
        t.Fatal(err)
    }
    base.Path += token
    str := base.String();

    req, err := http.NewRequest("DELETE", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.DELETE("/email/:token", HandleOptOutEmail)


    router.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"`+auth_user+`"}
    expected := regexp.MustCompile(`^OptOut:1,\n\{"First"\:"Michael","Last"\:"Luciano","Email"\:"`+auth_user+`"\}\s*$`)
    if !expected.MatchString(rr.Body.String()) {
        t.Errorf("handler returned unexpected body: got \n->%v<- want \n->%v<-",
            rr.Body.String(), expected)
    }
    // CHECK NEEDED FOR ALL EXTERNAL END POINTS:
    if ctype := rr.Header().Get("Access-Control-Allow-Origin"); ctype != "*" {
        t.Errorf("content type header does not match: got %v want %v",
            ctype, "*")
    }

    str =validateOptOut(auth_user)

    if (str !="success") {
        t.Errorf("handler Failed OptOut validation: got \n->%s<- wanted \n->success<-",
            str)
    }

}
//  Function Verifying OptOut is set and un-setting it for auth_user Test Case
func validateOptOut(email string)(string){
  if core.DbR == nil {
    if(Debug =="true"){fmt.Printf("in Update Core DB")}
    core.InitDB();
  }
  if(Debug =="true"){fmt.Printf("In validateOptOut email=%s\n",email)}
  // Check Email Preference Table
  rows , err := core.DbR.Query(`SELECT email,opt_out,verified
       FROM villagelibrary.email_preferences
       WHERE email = ? `,email) // ? =
  if err != nil {
   if(Debug =="true"){fmt.Printf("Error Getting Email_Preferences %v",err)}
     //panic(err.Error()) // proper error handling instead of panic in your app
   return ""
  }
  defer rows.Close()
  ep_email := ""
  optout := ""
  verified := ""

  rows.Next()
  err = rows.Scan(&ep_email,&optout,&verified)
  record :=fmt.Sprintf("%s %s %s",ep_email,optout,verified)
  if(Debug =="true"){fmt.Printf("Names Recieved = %s \n",record)}

  if(record != auth_user+" 1 2"){
   return fmt.Sprintf("Villager Not Added Correcly ->%s<- for email ->%s<-",record,email)
  }

  _, err2 := core.Db.Exec("UPDATE email_preferences SET opt_out=NULL WHERE email = ? ",email) // ? = placeholder
  if err2 != nil {
    return fmt.Sprintf("Success in OPTOUT\n Could Not UPDATE email_preferences SET opt_out=NULL, email ->%s<-\nerr=%v",email,err2)
  }

  return "success"
}
// Verify Error Handlers for OPT OUT on an Invalid Email (re-opt out)
func Test_InvalidOld_HandleOptOutEmail(t *testing.T){

    token :="154437649e257f8dc440597e7056ca7be9dc6db79c2dc98f4c2d0b09ed227fab4b5762ffebb9b79a73a3d93c0cab20617b35ce31d74d1dacfec53996e5f461182d1f790bd82c298f3631ef7371e3"
    if(Debug =="true"){fmt.Println("Token=",token) }

    base, err := url.Parse("https://api.thecaringvillage.org/email/")
    if err != nil {
        t.Fatal(err)
    }
    base.Path += token
    str := base.String();

    req, err := http.NewRequest("DELETE", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.DELETE("/email/:token", HandleOptOutEmail)

    router.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"`+auth_user+`"}
    expected := regexp.MustCompile(`^OptOut:1,\n\{"First"\:"Invalid","Last"\:"Token","Email"\:"InvalidToken"\}\s*$`)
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
// Verify Error Handlers for OPT Out on an invalid Token
func Test_InvalidJunkToken_HandleOptOutEmail(t *testing.T){
    //Name, token := core.GetVillagerName(auth_user)
    token :="154437649e257f8dc440597e7056ca7d0b09ed227fab4b5762ffebb9b79a73a3d93c0cab20617b35ce31d74d1dacfec53996e5f461182d1f790bd82c298f3631ef7371e3"
    if(Debug =="true"){fmt.Println("Token=",token) }

    base, err := url.Parse("https://api.thecaringvillage.org/email/")
    if err != nil {
        t.Fatal(err)
    }
    base.Path += token
    str := base.String();

    req, err := http.NewRequest("DELETE", str,nil)

    rr := httptest.NewRecorder()
    router := httprouter.New();
    router.DELETE("/email/:token", HandleOptOutEmail)

    router.ServeHTTP(rr, req)
//    router.ServeHTTP(rr, req)
    // Check the status code is what we expect.
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v",
            status, http.StatusOK)
    }
    //{"First":"Michael","Last":"Luciano","Email":"`+auth_user+`"}
    expected := regexp.MustCompile(`^OptOut:1,\n\{"First"\:"Invalid","Last"\:"Token","Email"\:"InvalidToken"\}\s*$`)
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
