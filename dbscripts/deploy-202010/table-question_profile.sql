# ************************************************************
# Sequel Pro SQL dump
# Version 5446
#
# https://www.sequelpro.com/
# https://github.com/sequelpro/sequelpro
#
# Host: 127.0.0.1 (MySQL 5.5.5-10.1.38-MariaDB)
# Database: villagelibrary
# Generation Time: 2020-10-26 07:28:23 +0000
# ************************************************************


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8 */;
SET NAMES utf8mb4;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;


# Dump of table question_profile
# ------------------------------------------------------------

DROP TABLE IF EXISTS `question_profile`;

CREATE TABLE `question_profile` (
  `question_id` int(11) NOT NULL,
  `profile_id` int(45) NOT NULL,
  PRIMARY KEY (`question_id`,`profile_id`),
  KEY `qp_profile_id_idx` (`profile_id`),
  CONSTRAINT `qp_profile_id` FOREIGN KEY (`profile_id`) REFERENCES `profiles` (`id`) ON DELETE NO ACTION ON UPDATE NO ACTION,
  CONSTRAINT `qp_question_id` FOREIGN KEY (`question_id`) REFERENCES `questions` (`id`) ON DELETE NO ACTION ON UPDATE NO ACTION
) ENGINE=InnoDB DEFAULT CHARSET=latin1;

LOCK TABLES `question_profile` WRITE;
/*!40000 ALTER TABLE `question_profile` DISABLE KEYS */;

INSERT INTO `question_profile` (`question_id`, `profile_id`)
VALUES
	(8,1),
	(9,1),
	(10,1),
	(11,1),
	(12,1),
	(13,1),
	(14,1),
	(16,1),
	(17,1),
	(18,1),
	(19,1),
	(20,1),
	(21,1),
	(22,1),
	(23,1),
	(24,1),
	(25,1),
	(26,1),
	(27,1),
	(28,1),
	(29,1),
	(30,1),
	(31,5),
	(32,5),
	(33,5),
	(34,5),
	(35,5),
	(36,5),
	(37,5),
	(38,5),
	(39,5),
	(40,5),
	(41,5),
	(42,5),
	(43,5),
	(44,5),
	(45,5),
	(46,5),
	(47,5),
	(48,5),
	(49,5),
	(50,1),
	(51,1),
	(52,1),
	(53,1),
	(54,1),
	(55,1),
	(56,1),
	(57,1),
	(58,1),
	(59,5),
	(60,5),
	(61,5),
	(62,5),
	(63,5),
	(64,5),
	(65,5),
	(66,5),
	(67,5),
	(68,5),
	(69,5),
	(70,5),
	(71,5),
	(72,5),
	(73,5),
	(74,5),
	(75,5),
	(76,5),
	(77,5),
	(78,5),
	(79,5),
	(80,5),
	(81,5),
	(82,5),
	(83,5),
	(84,5),
	(85,5);

/*!40000 ALTER TABLE `question_profile` ENABLE KEYS */;
UNLOCK TABLES;



/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;
/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
