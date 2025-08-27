CREATE TABLE `villager_sponsor` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(255) DEFAULT NULL,
  `email` varchar(255) DEFAULT NULL,
  `mobile` varchar(255) DEFAULT NULL,
  `villager_id` int(11) NOT NULL,
  `relationship` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `villager_id` (`villager_id`),
  CONSTRAINT `sponsor_villager_id` FOREIGN KEY (`villager_id`) REFERENCES `villager` (`id`) ON DELETE NO ACTION ON UPDATE NO ACTION
) ENGINE=InnoDB AUTO_INCREMENT=1;

CREATE TABLE `youth_guide_pairs` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `youth_id` int(11) DEFAULT NULL,
  `guide_id` int(11) DEFAULT NULL,
  `match_percent` float DEFAULT NULL,
  `available_options_count` int(11) DEFAULT NULL,
  `matched_options_count` int(11) DEFAULT NULL,
  `must_haves_pass` tinyint(4) DEFAULT NULL,
  `must_not_haves_pass` tinyint(4) DEFAULT NULL,
  `selected` tinyint(4) DEFAULT NULL,
  `manual` tinyint(4) DEFAULT NULL,
  `created` datetime DEFAULT NULL,
  `updated` datetime DEFAULT NULL,
  `selected_date` datetime DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;



CREATE TABLE `youth_guide_match_data` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `pair_id` int(11) DEFAULT NULL,
  `attribute` varchar(255) DEFAULT NULL,
  `total_count` int(11) DEFAULT NULL,
  `matching_count` int(11) DEFAULT NULL,
  `youth_option_ids` varchar(255) DEFAULT NULL,
  `youth_free_form` text DEFAULT NULL,
  `guide_option_ids` varchar(255) DEFAULT NULL,
  `guide_free_form` text DEFAULT NULL,
  `youth_matching_option_ids` varchar(255) DEFAULT NULL,
  `guide_matching_option_ids` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `id` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;


CREATE TABLE `youth_guide_filter_data` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `pair_id` bigint(20) unsigned DEFAULT NULL,
  `filter_type` enum('MustHave','MustNotHave') DEFAULT NULL,
  `parameter` varchar(255) DEFAULT NULL,
  `youth_option_ids` varchar(255) DEFAULT NULL,
  `guide_option_ids` varchar(255) DEFAULT NULL,
  `matching_youth_option_id` int(11) DEFAULT NULL,
  `matching_guide_option_id` int(11) DEFAULT NULL,
  `guide_attribute` varchar(255) DEFAULT NULL,
  `youth_attribute` varchar(255) DEFAULT NULL,
  `pass` tinyint(4) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `id` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;


