ALTER TABLE villager ADD COLUMN profile_id int(11) NOT NULL DEFAULT 1;
ALTER TABLE villager ADD COLUMN created datetime DEFAULT NULL;
ALTER TABLE villager ADD COLUMN modified datetime DEFAULT NULL;

ALTER TABLE villager ADD CONSTRAINT `villager_profile_id` FOREIGN KEY (`profile_id`) REFERENCES `profiles` (`id`) ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE villager DROP INDEX email_UNIQUE;

