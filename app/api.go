package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/rs/cors"
	"github.com/thevillage/villageplaning/api"
	"github.com/thevillage/villageplaning/core"
)

func Index(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    fmt.Fprint(w, "Welcome!\n")
}
/*
func Hello(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
    fmt.Fprintf(w, "hello, %s!\n", ps.ByName("name"))
}
*/
func main() {

    flag.Parse()
    listener := flag.Arg(0)
    // string to int
    port, err := strconv.Atoi(listener)
    if err != nil {
        // handle error
        fmt.Println("Error win InputArg->",err,"Setting Default 8081")
        listener=":8080"
    }else{
      listener=fmt.Sprintf(":%d",port)
    }
    fmt.Println("->",listener,"<-Created")

    router := httprouter.New()
    router.HandleOPTIONS=true;


    core.InitDB();
    router.GET("/", Index)
    //router.GET("/hello/:name", Hello)

    // All endpoints for Auth
		router.POST("/auth", api.HandleAuth)
    router.POST("/reauth", api.HandleRefreshAuth)
    router.GET("/auth", api.HandleGetAuthStatus)

    // All endpoints for Login
    router.POST("/village-user", api.HandleCreateVillageUser)
    router.POST("/login", api.HandleLogin)
    router.GET("/login", api.HandleGetLoginStatus)
    router.POST("/relogin", api.HandleRefreshLogin)
    // Password Reset
    router.POST("/reset_password", api.HandleResetPassword)
    router.POST("/update_password", api.HandleUpdatePassword)


    // All endpoints for foster youth Login
    router.POST("/foster-user", api.HandleCreateFosterYUser)
    router.POST("/foster-login", api.HandleFosterYLogin)
    router.GET("/foster-login", api.HandleGetLoginStatus)
    router.POST("/foster-relogin", api.HandleRefreshFosterYLogin)
    router.POST("/reg/youths",api.HandleRegYouths)





    // All endpoints for Email
		router.GET("/email/:token", api.HandleEmailValidate)
    router.DELETE("/email/:token", api.HandleOptOutEmail)

    // All endpoints for Gender
		router.GET("/gender", api.HandleGetGender)
    router.POST("/gender/:gender", api.HandlePostGender)
    router.DELETE("/gender/:gender_id", api.HandleDeleteGender)

    // All endpoints for Villager
    router.POST("/reg/villager", api.HandleRegVillager)
    router.GET("/villager", api.HandleGetVillager)
    router.POST("/update_villager", api.HandleUpdateVillager)

      // NOT USED ON SITE
    // router.POST("/villager", api.HandlePostVillager)

    // All endpoints for admin
    router.GET("/villagers", api.HandleGetVillagers)
    router.GET("/admin/emailpref", api.HandleAdminEmailPref)


    // All endpoints for Organization
    router.POST("/org", api.HandlePostOrganization)
    router.GET("/org/:value", api.HandleGetOrganization)

    // All endpoints for Profile
    router.GET("/profile", api.HandleGetProfile)
    router.POST("/profile", api.HandlePostProfile)
    router.DELETE("/profile", api.HandleDeleteProfile)


    // All endpoints for Questions
    router.GET("/question", api.HandleGetQuestion)
    router.POST("/question", api.HandlePostQuestion)
    router.DELETE("/question", api.HandleDeleteQuestion)


    // All endpoints for Questions Profile
    router.GET("/question/profile", api.HandleGetQuestionByProfile)
 // NOT NEEDED AT THIS TIME
          //router.POST("/question/profile", api.HandleAddQuestionWithProfile)
          //router.DELETE("/question/profile", api.HandleDeleteQuestionProfile)
          //router.POST("/question/byid/:ques_id/profile/:profile_id", api.HandleAddQuestionToProfle)

    // All endpoints for Options
    router.GET("/question/options", api.HandleGetQuestionOptions)
    router.GET("/question/profile/options",api.HandleGetProfileOptions)
    // NOT NEEDED AT THIS TIME
          //    router.POST("/question/options/:ques_id", api.HandlePostQuestionOption)
          //    router.DELETE("/question/options/:option_id", api.HandleDeleteQuestionOption)

    // All endpoints for Race And Ethnicity
    router.GET("/race_ethnicity", api.HandleGetR_E)
    router.GET("/villager/race_ethnicity", api.HandleGetVillagersR_E)
    router.POST("/villager/race_ethnicity", api.HandlePostVillagersR_E)

    // All endpoints for Education
    router.GET("/education", api.HandleGetEducation)
    router.GET("/villager/education", api.HandleGetVillagersEducation)
    router.POST("/villager/education", api.HandlePostVillagersEducation)

    // All endpoints for Religion
    router.GET("/religion", api.HandleGetReligion)
    router.GET("/villager/religion", api.HandleGetVillagersReligion)
    router.POST("/villager/religion", api.HandlePostVillagersReligion)


    //  End Points for Villager Question Options VQO
    router.GET("/question/villagers", api.HandleGetVQO_ByQuestion)
    router.GET("/question/villager/options", api.HandleGetVQO_ByVillager)
    router.POST("/question/villager/option", api.HandlePostVQO)
    router.POST("/question/villager/options", api.HandlePostMultipleVQOs)

    // Endpoints for Video
    router.POST("/video", api.HandlerPostVideo)
    router.GET("/video", api.HandlerListVideo)
    router.DELETE("/video/:id", api.HandlerDeleteVideo)
    router.GET("/video/slugs", api.HandlerListVideoSlugs)

    // pairing endpoints
    router.GET("/pairing/list", api.HandlePairingList)
    router.GET("/guide/list", api.HandlerGuideList)
    router.GET("/youth/list", api.HandlerYouthList)
    router.GET("/pairing/youth/list", api.HandlePairingYouthList)
    router.GET("/pairing/guide/list", api.HandlePairingGuideList)
    router.GET("/options/list", api.HandleOptionsList)
    router.POST("/pairing/select", api.HandleSelectPair)
    router.POST("/pairing/remove", api.HandleRemovePair)

    router.GET("/guide/infolist/csv", api.HandlerDownloadGuideInfoCSV)
    router.GET("/youth/infolist/csv", api.HandlerDownloadYouthInfoCSV)
    router.GET("/pairing/guide/csv", api.HandleGuideYouthListCSV)
    
    c := cors.New(cors.Options{
      AllowedOrigins: []string{ "https://dev.thecaringvillage.org", "https://admin.dev.thecaringvillage.org", "https://thecaringvillage.org", "https://www.thecaringvillage.org", "https://admin.thecaringvillage.org"},
      AllowedMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
      AllowedHeaders: []string{"Authorization", "Content-Type"},
    })
     log.Fatal(http.ListenAndServe(listener, c.Handler(router)))

/*

    // All endpoints for Race And Ethnicity
		router.POST("/race_ethnicity/:r_e", api.HandlePostR_E)
    router.GET("/race_ethnicity", api.HandleGetR_E)

    log.Fatal(http.ListenAndServe(listener, router))

*/

}
