package core

import (
	"log"
)

type Youth struct{

	Id int
	FirstName string
	LastName string
	Mobile string
	Zip string
	DOB string
	Gender string
	FormerFoster string
	HowHeared         string
	Ethinicity string
	CurrentHousingSituation string
	LevelOfEducation string
	CurrentEnrolledInScholl string
	EmploymentStatus string
	SubjectsAccel string
	SubjectStruggle string
	HobbiesEnjoy string
	HobbiesTry string
	SkillsToLearn string
	AccomplishmentOne string
	AccomplishmentTwo string
	AccomplishmentThree string
	FosterCareOne string
	FosterCareTwo string
	FosterCareThree string
	PeopleKnowAboutYouOne string
	PeopleKnowAboutYouTwo string
	PeopleKnowAboutYouThree string
	VillageSponsorName string
	VillageSponsorEmail string
	VillageSponsorMobile string
	VillageSponsorRelationship string
	GeneralComments string
}



func RegYouths (youth *Youth)(int,error){
	if(Debug=="true"){log.Print("In Register Youth \n")}
	if Db == nil{
		if(Debug == "true"){log.Printf("In update DB")}
		InitDB();
	}

	insertQuery,err := Db.Exec(`INSERT INTO villagelibrary.youths
		(
			first_name,
			last_name,
			zip,
			mobile,
			gender,
			former_foster,
			date_of_birth,
			how_heard_villager,
			ethinicity,
			current_housing_situation,
			level_of_education,
			current_enrollment,
			employment_status,
			subjects_accel,
			subjects_struggle,
			hobbies_do_enjoy,
			hobbies_try,
			village_sponsor_name,
			village_sponsor_relationship,
			village_sponsor_email,
			village_sponsor_mobile,
			general_comments
		)VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		youth.FirstName,
		youth.LastName,
		youth.Zip,
		youth.Mobile,
		youth.Gender,
		youth.FormerFoster,
		youth.DOB,
		youth.HowHeared,
		youth.Ethinicity,
		youth.CurrentHousingSituation,
		youth.LevelOfEducation,
		youth.CurrentEnrolledInScholl,
		youth.EmploymentStatus,
		youth.SubjectsAccel,
		youth.SubjectStruggle,
		youth.HobbiesEnjoy,
		youth.HobbiesTry,
		youth.VillageSponsorName,
		youth.VillageSponsorRelationship,
		youth.VillageSponsorEmail,
		youth.VillageSponsorMobile,
		youth.GeneralComments)

	if err != nil{
	if(Debug=="true"){
		log.Printf("Error in Insert INTO villagerlibrary.youths %e",err)
	}
	return -1,err
	}

	lastYouthId,err := insertQuery.LastInsertId()
	
	if err != nil{
		log.Printf("Error in getting last insert Id %e",err);
	}

	log.Println(lastYouthId)




_insert,err := Db.Exec(`
INSERT INTO villagelibrary.youth_information
(
	youth_id,
		accomplishment_one,
		accomplishment_two,
		accomplishment_three,
		foster_care_one,
		foster_care_two,
		foster_care_three,
		about_you_one,
		about_you_two,
		about_you_three

)VALUES(?,?,?,?,?,?,?,?,?,?)`,
lastYouthId,
youth.AccomplishmentOne,
youth.AccomplishmentTwo,
youth.AccomplishmentThree,
youth.FosterCareOne,
youth.FosterCareTwo,
youth.FosterCareThree,
youth.PeopleKnowAboutYouOne,
youth.PeopleKnowAboutYouTwo,
youth.PeopleKnowAboutYouThree)


if err != nil{
	if(Debug=="true"){
		log.Printf("Error in Insert INTO villagerlibrary.youth_information %e",err)
	}
	return -1,err
	}

	lastId,err := _insert.LastInsertId()
	if err != nil{
		log.Printf("Error in getting last insert id %e",err)
	}
	
	log.Println(lastId);


	rows , err := Db.Query(`SELECT id FROM youths
           WHERE mobile=? `,youth.Mobile) // ? = placeholder
       if err != nil {
         if(Debug=="true"){log.Printf("Error in SELECT id FROM Youth %v ",err)}
         return -1,err
       }
       defer rows.Close() // Close the statement when we leave main() / the program terminates
       rows.Next()
       var youthId int
       err = rows.Scan(&youthId)
       if(Debug=="true"){
         log.Printf("Registered Youth %s with %d\n",youth.Mobile,youthId)
       }

	   return youthId, err
	   
}



