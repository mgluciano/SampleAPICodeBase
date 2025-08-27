package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/thevillage/villageplaning/core"
)
const (
  loginform = `/loginform.html`
)
var (
  // GEt Domain from Enviroment Variables.
  domain = os.Getenv("Domain")
)

func main() {
  // Get the Dynamic Port for Running server Instance
  flag.Parse()
  listener := flag.Arg(0)
  // string to int
  port, err := strconv.Atoi(listener)
  if err != nil {
      // handle error
      fmt.Println("Error win InputArg->",err,"Setting Default 8081")
      listener=":8081"
  }else{
    listener=fmt.Sprintf(":%d",port)
  }
  if(core.Debug=="true"){fmt.Println("->",listener,"<-Created")}


//  dir := "/home/website"
  if(core.Debug=="true"){fmt.Println("In Main")}
  changeHeaderThenServe := func(h http.Handler) http.HandlerFunc {
      return func(w http.ResponseWriter, r *http.Request) {
        // Add caching headers
        w.Header().Set("age", "0")
        w.Header().Set("cache-control", "public, max-age=0, must-revalidate")
        
        // Perminently 301 Redirect thecaringvillage.com -thecaringvillage.org
        reCOM := regexp.MustCompile(`thecaringvillage.com`)
        if(reCOM.MatchString(r.Host)){
          if(core.Debug=="true"){fmt.Printf("Redirecting to %s\n", domain+r.URL.Host+r.URL.Path)}
          http.Redirect(w, r, domain+r.URL.Host+r.URL.Path, 301)
        }

        //Handle CSS Files
        reCSS := regexp.MustCompile(`.css$`)
        //Handle JS Files
        reJS  := regexp.MustCompile(`.js$`)

        // Handle Login page
        reLogin  := regexp.MustCompile(`\/loginform.html`)

        // Handle form_profile
        reProfile  := regexp.MustCompile(`\/caring_adult_question_form.html`)


        //secure email check
        reEmail  := regexp.MustCompile(`\/email\/validate\.html`)

        //secure user creation check
        reUser  := regexp.MustCompile(`\/email\/user_creation\.html`)

        //secure update password check
        reUpdatePassword  := regexp.MustCompile(`\/email\/update_password\.html`)

        //  Directory Files
        reDir := regexp.MustCompile(`\/images\/|\/js\/|\/css\/|\/fonts\/|\/scss\/|\/site\/|\/videos\/|\/format.html|\/footer.html|\/cookiecheck3EICICB3.html`)

        //Re Fore
        reForm := regexp.MustCompile(`form`)

        if (reCSS.MatchString(r.URL.Path)  ){
          w.Header().Set("Content-Type", "text/css")
          h.ServeHTTP(w, r)

          //fmt.Printf("value %s has CSS\n",r.URL.Path)
        }else if (reJS.MatchString(r.URL.Path)  ){
          w.Header().Set("Content-Type", "text/javascript")
          h.ServeHTTP(w, r)

          //fmt.Printf("value %s has JS\n",r.URL.Path)
        }else if (reDir.MatchString(r.URL.Path)){
            if(core.Debug=="true"){log.Printf("Skipped File or Location\n",r.URL.Path)}
            h.ServeHTTP(w, r)
        }else if (reProfile.MatchString(r.URL.Path) ) {
          if(core.Debug =="true"){fmt.Println("On Profile Form Page",r.URL.Path)};

          if(!CheckSession(w,r)){
            if(core.Debug=="true"){log.Printf("\n\nBad Session->%s%s\n",domain,loginform)}
            http.Redirect(w, r, domain+loginform, 302)
          }
          h.ServeHTTP(w, r)
        }else if (reLogin.MatchString(r.URL.Path) ) {
          // On Login Page Don't Check Session
          if(core.Debug =="true"){fmt.Println("On Login Page",r.URL.Path)};
          //http.Redirect(w, r, "domain+"/", 302)
          // Adding  CSRF Token to Page
          val := `ad8d2125b905fa10d371d311ae2fa5c4c3b9338442c20758699989b50e444097bd0f55eb6ea088e587e5ead4a80d3d72b204c4827bd64d5498caf63305faed244162bf60c5897bf6249b`;

//          val := core.GetCSRFToken();
          // Create Cookie for CSRF token
          expiration := time.Now().Add(365 * 24 * time.Hour)
//          cookie    :=    http.Cookie{Name: "csrftoken",Path:"/",Value:val,Expires:expiration,Domain:".thecaringvillage.org"}
          cookie    :=    http.Cookie{Name: "csrftoken",Path:"/",Value:val,Expires:expiration}
          http.SetCookie(w, &cookie)
          h.ServeHTTP(w, r)
        }else {// NOT On Login Page Check Session
          //if(core.Debug=="true"){log.Printf("Checking Session For->%s\n",r.URL.Path)}
          if (reEmail.MatchString(r.URL.Path)  ){
            //fmt.Printf("in secure EmailCheck %s\n",r.URL.Path)
            s,ok := r.URL.Query()["token"]
            token :=""
            if(!ok){
              token = ""
            }else{
              token=s[0]
            }
            if(core.Debug=="true"){fmt.Printf("in secure EmailCheck %s\ttoken=>%s\n",r.URL.Path,token)}
            expiration := time.Now().Add(2 * time.Hour)
            cookie    :=    http.Cookie{Name: "emailT",Path:"/",Value:token,Expires:expiration}
            http.SetCookie(w, &cookie)

          }else if ((reUser.MatchString(r.URL.Path))  ){
            s,ok := r.URL.Query()["token"]
            token :=""
            if(!ok){
              token = ""
            }else{
              token=s[0]
            }
            if(core.Debug=="true"){fmt.Printf("in secure user_creation Page %s\ttoken=>%s\n",r.URL.Path,token)}
            expiration := time.Now().Add(2 * time.Hour)
            cookie    :=    http.Cookie{Name: "emailT",Path:"/",Value:token,Expires:expiration}
            http.SetCookie(w, &cookie)

            if(core.Debug=="true"){fmt.Printf("On a user_creation  Page ->%s<-\n",r.URL.Path)}

            //fmt.Printf("NEXTnew2\n\n");
            // Get CSRF token
            val := `ad8d2125b905fa10d371d311ae2fa5c4c3b9338442c20758699989b50e444097bd0f55eb6ea088e587e5ead4a80d3d72b204c4827bd64d5498caf63305faed244162bf60c5897bf6249b`;

//            val := core.GetCSRFToken();
            //fmt.Println("NEXT")
            if(core.Debug=="true"){fmt.Printf("Adding CSRFT Token ->%s<-\n",val)}
            // Create Cookie for CSRF token
            cookie2   :=    http.Cookie{Name: "csrftoken",Path:"/",Value:val,Expires:expiration}
            http.SetCookie(w, &cookie2)
            //.Println("LAST")

          }else if ((reUpdatePassword.MatchString(r.URL.Path))  ){
            s,ok := r.URL.Query()["token"]
            token :=""
            if(!ok){
              token = ""
            }else{
              token=s[0]
            }
            if(core.Debug=="true"){fmt.Printf("in secure update_password Page %s\ttoken=>%s\n",r.URL.Path,token)}
            expiration := time.Now().Add(2 * time.Hour)
            cookie    :=    http.Cookie{Name: "emailT",Path:"/",Value:token,Expires:expiration}
            http.SetCookie(w, &cookie)

            if(core.Debug=="true"){fmt.Printf("On a update_password  Page ->%s<-\n",r.URL.Path)}

            //fmt.Printf("NEXTnew2\n\n");
            // Get CSRF token
            val := `ad8d2125b905fa10d371d311ae2fa5c4c3b9338442c20758699989b50e444097bd0f55eb6ea088e587e5ead4a80d3d72b204c4827bd64d5498caf63305faed244162bf60c5897bf6249b`;

//            val := core.GetCSRFToken();
            //fmt.Println("NEXT")
            if(core.Debug=="true"){fmt.Printf("Adding CSRFT Token ->%s<-\n",val)}
            // Create Cookie for CSRF token
            cookie2   :=    http.Cookie{Name: "csrftoken",Path:"/",Value:val,Expires:expiration}
            http.SetCookie(w, &cookie2)
            //.Println("LAST")

          }else if ((reForm.MatchString(r.URL.Path))  ){
            if(core.Debug=="true"){fmt.Printf("On a Form Page ->%s<-\n",r.URL.Path)}

            //fmt.Printf("NEXTnew2\n\n");
            // 20191013 Temp Solution USE Valid CSRF token
            //core.GetCSRFToken();

            // Get CSRF token
            val := `ad8d2125b905fa10d371d311ae2fa5c4c3b9338442c20758699989b50e444097bd0f55eb6ea088e587e5ead4a80d3d72b204c4827bd64d5498caf63305faed244162bf60c5897bf6249b`;

          //  val := core.GetCSRFToken();
            //fmt.Println("NEXT")
            if(core.Debug=="true"){fmt.Printf("Adding CSRFT Token ->%s<-\n",val)}
            // Create Cookie for CSRF token
            expiration := time.Now().Add(365 * 24 * time.Hour)
            cookie    :=    http.Cookie{Name: "csrftoken",Path:"/",Value:val,Expires:expiration}
            http.SetCookie(w, &cookie)


          }
        h.ServeHTTP(w, r)
      }
        // Being written for all entries
        //h.ServeHTTP(w, r)

      }// End of func(w http.ResponseWriter, r *http.Request)
  }// End of changeHeaderThenServe func

  //  Create Web Server
  webDirectory, found := os.LookupEnv("WebDirectory")
  if ( ! found) {
    webDirectory = "/home/website"
  }
  http.Handle("/", changeHeaderThenServe(http.FileServer(http.Dir(webDirectory))))

  log.Fatal(http.ListenAndServe(listener, nil))

}

func ReadCookieServer(Cname string,w http.ResponseWriter, req *http.Request) (string){

    // read cookie
    //log.Println(Cname)

    var cookie,err = req.Cookie(Cname)
//    log.Println(cookie)
    if err == nil {
        return cookie.Value
    }
    return ""
}

func CheckSession(w http.ResponseWriter, req *http.Request)(bool){
  s := ReadCookieServer("session",w,req)
  if(core.Debug=="true"){log.Println("\nHERE IN CHECK SESSION->",s,"<-")}
  if s == "" {
    // Delete cookie since it was invalid MaxAge:-1
    cookie    :=    http.Cookie{Name: "session",Path:"/",MaxAge:-1,Value:""}
    http.SetCookie(w, &cookie)
    return false
  }

  _, val := core.CheckLogin(s)
  //opts,_ := json.Marshal(user)

  if !val {
    if(core.Debug=="true"){log.Printf("\n\n\nFALSE Session\nBOOL=%t\n",val)}
    // Delete cookie since it was invalid MaxAge:-1
    cookie    :=    http.Cookie{Name: "session",Path:"/",MaxAge:-1,Value:""}
    http.SetCookie(w, &cookie)
    return false
  }
  _,session,_ := core.ReLogin(s)
  if(core.Debug=="true"){log.Println("\nReWrite SESSION ",session)}
//  cookie    :=    http.Cookie{Name: "session",Path:"/",Value:session,Domain:".thecaringvillage.org"}
  cookie    :=    http.Cookie{Name: "session",Path:"/",Value:session}
  http.SetCookie(w, &cookie)

  return true
}
//func CheckEmail(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
//    .Fprintf(w, "hello, %s!\n", ps.ByName("name"))
//}
