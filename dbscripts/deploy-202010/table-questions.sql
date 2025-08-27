

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8 */;
SET NAMES utf8mb4;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;


# Dump of table questions
# ------------------------------------------------------------

DROP TABLE IF EXISTS `questions`;

CREATE TABLE `questions` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `question` varchar(255) NOT NULL,
  `radio_button` tinyint(4) NOT NULL,
  `required` tinyint(4) NOT NULL,
  PRIMARY KEY (`id`),
  KEY `index2` (`question`),
  KEY `index3` (`required`)
) ENGINE=InnoDB DEFAULT CHARSET=latin1;

LOCK TABLES `questions` WRITE;
/*!40000 ALTER TABLE `questions` DISABLE KEYS */;

INSERT INTO `questions` (`id`, `question`, `radio_button`, `required`)
VALUES
	(8,'Please choose the sexual orientation that best describes you (optional):',1,0),
	(9,'Age of youth that I\'m comfortable helping (select all that apply):',0,1),
	(10,'Gender of youth that I\'m comfortable helping (select all that apply):\n',0,1),
	(11,'Race/ethnicity of youth that I\'m comfortable helping (select all that apply):',0,1),
	(12,'Religion of youth that I\'m comfortable helping (select all that apply):',0,1),
	(13,'I prefer to help youth that live within the following distance of my zip code (optional):',1,0),
	(14,'I\'m interested in opportunities to help youth in the following areas (select all that apply):',0,1),
	(15,'I hope The Village allows me...',0,1),
	(16,'Life skills that I consider myself somewhat of an expert (optional):',0,0),
	(17,'I\'m interested in helping youth in the following ways (select all that apply):',0,1),
	(18,'Hobbies (optional)',0,0),
	(19,'Work Experience (optional)',0,0),
	(20,'Sexual orientation of youth that I\'m comfortable helping (select all that apply):',0,1),
	(21,'Please choose a race or ethnicity that best describes you (optional):',0,0),
	(22,'Please choose a religious affiliation you most identify with (optional):',1,0),
	(23,'Please choose the highest level of education attained (optional):',1,0),
	(24,'Please choose the gender that best describes you:',1,1),
	(25,'By participating in The Village I hope that...',0,1),
	(26,'Colleges/Universities Attended (optional):',1,0),
	(27,'Fields of Study (e.g. marketing, automotive technology, etc) (optional)',1,0),
	(28,'Past Employers or Industry (optional)',1,0),
	(29,'Past Functional Areas (optional)',1,0),
	(30,'Referring Organization (if any) (optional)',0,0),
	(31,'What hobbies/activities do you enjoy?',0,1),
	(32,'What life skills would you like to learn or improve?',0,1),
	(33,'What\'s your \"go to\" song (title and artist)?',0,0),
	(34,'Who\'s someone famous that you\'d like to meet (living or not)?',0,0),
	(35,'If you could visit anywhere in the world, where would you go?',0,0),
	(36,'Which gender best describes you?',1,1),
	(37,'What race/ethnicity are you (select all that apply)?',0,0),
	(38,'What is your religion?',0,0),
	(39,'Which school subject(s) do you accel at?',0,0),
	(40,'Which school subject(s) do you struggle with?',0,0),
	(41,'What\'s your current employment status?',1,0),
	(42,'What 1-3 things about foster care do you think everyone should know?',1,0),
	(43,'What 1-3 things about foster care do you think everyone should know?',1,0),
	(44,'Which hobbies/activities would you like to try?',0,1),
	(45,'Near-term goals: What are 1-3 things that you\'d like some help accomplishing in the next 0-3 months?',0,1),
	(46,'Longer-term goals: What are 1-3 things that you\'d like some help accomplishing in the next 4+ months?',0,1),
	(47,'What are three careers that you think you might be interested in pursuing? ',0,1),
	(48,'I hope The Village can help me... ',0,1),
	(49,'What\'s the highest grade level you\'ve completed?',1,0),
	(50,'Professional fields in which I have experience:',0,1),
	(51,'Ways I might be able to help youth with finding a job:',0,0),
	(52,'Monetary and non-monetary donations I can potentially help with:',0,1),
	(53,'Hobbies I would be interested in sharing:',0,1),
	(54,'Life skills I may be able to teach:',0,1),
	(55,'Other ways I can help:',0,1),
	(56,'How I heard about The Village:',0,1),
	(57,'General comments:',0,0),
	(58,'Estimated frequency of potentially helping:',1,1),
	(59,'Select Gender',1,1),
	(60,'Are you a former youth?',1,1),
	(61,'Select Ethnicity',1,1),
	(62,'Current housing situation:',1,1),
	(63,'Current employment status:',1,1),
	(64,'Currently enrolled in school?',1,1),
	(65,'Level of education/training completed:',1,1),
	(66,'School subjects you accel at:',0,1),
	(67,'School subjects you struggle the most with:',0,1),
	(68,'What hobbies/activities do you enjoy?',0,1),
	(69,'What hobbies/activities would you like to try?',0,1),
	(70,'Careers I might be interested in or want to learn about:',0,1),
	(71,'What life skill(s) would you like to learn or improve?',0,1),
	(72,'List 1-3 things that you would like some help accomplishing in the next 1-3 months:',1,1),
	(73,'List 1-3 things that you think everyone should know about foster care:',1,1),
	(74,'List 1-3 things that you think people should know about you:',1,1),
	(75,'How you heard about The Village:',0,1),
	(76,'General comments or questions:',0,0),
	(77,'Select Religion',1,1),
	(78,'Race/Ethnicity',0,0),
	(79,'Gender',0,0),
	(80,'Age',0,0),
	(81,'Religion',0,0),
	(82,'Race/Ethnicity',0,0),
	(83,'Gender',0,0),
	(84,'Age',0,0),
	(85,'Religion',0,0);

/*!40000 ALTER TABLE `questions` ENABLE KEYS */;
UNLOCK TABLES;



/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;
/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
