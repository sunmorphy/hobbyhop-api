-- SQL Schema for the Local Hobby Finder application
-- Designed for a relational database like MySQL or PostgreSQL.
-- Timezone set for West Indonesia Time (WIB)

SET time_zone = '+07:00';

-- -----------------------------------------------------
-- Table `users`
-- Stores user profile information.
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `users` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(50) NOT NULL,
  `display_name` VARCHAR(100) NOT NULL,
  `email` VARCHAR(255) NOT NULL,
  `password_hash` VARCHAR(255) NOT NULL,
  `device_id` VARCHAR(255) NOT NULL,
  `profile_photo_url` VARCHAR(255) NULL,
  `bio` TEXT NULL,
  `city` VARCHAR(100) NULL,
  `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `fcm_token` TEXT NULL,
  PRIMARY KEY (`id`),
  UNIQUE INDEX `username_UNIQUE` (`username` ASC),
  UNIQUE INDEX `email_UNIQUE` (`email` ASC),
  UNIQUE INDEX `device_id_UNIQUE` (`device_id` ASC)
) ENGINE=InnoDB;


-- -----------------------------------------------------
-- Table `hobbies`
-- A master list of all available hobbies.
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `hobbies` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(100) NOT NULL,
  `category` VARCHAR(50) NULL,
  `image_url` VARCHAR(255) NULL,
  PRIMARY KEY (`id`),
  UNIQUE INDEX `name_UNIQUE` (`name` ASC)
) ENGINE=InnoDB;


-- -----------------------------------------------------
-- Table `events`
-- Stores information about each event created by users.
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `events` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(255) NOT NULL,
  `description` TEXT NULL,
  `start_time` DATETIME NOT NULL,
  `end_time` DATETIME NULL,
  `location_name` VARCHAR(255) NULL,
  `latitude` DECIMAL(10, 8) NULL,
  `longitude` DECIMAL(11, 8) NULL,
  `city` VARCHAR(100) NOT NULL,
  `max_attendees` INT UNSIGNED NOT NULL DEFAULT 0,
  `is_private` BOOLEAN NOT NULL DEFAULT FALSE,
  `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `hobby_id` INT UNSIGNED NOT NULL,
  `organizer_id` INT UNSIGNED NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `fk_events_hobbies_idx` (`hobby_id` ASC),
  INDEX `fk_events_users_idx` (`organizer_id` ASC),
  INDEX `idx_city` (`city` ASC),
  CONSTRAINT `fk_events_hobbies`
    FOREIGN KEY (`hobby_id`)
    REFERENCES `hobbies` (`id`)
    ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT `fk_events_users`
    FOREIGN KEY (`organizer_id`)
    REFERENCES `users` (`id`)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB;


-- -----------------------------------------------------
-- Table `event_attendees` (Join Table)
-- Links users to the events they are attending (Many-to-Many).
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `event_attendees` (
  `user_id` INT UNSIGNED NOT NULL,
  `event_id` INT UNSIGNED NOT NULL,
  `joined_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`, `event_id`),
  INDEX `fk_event_attendees_events_idx` (`event_id` ASC),
  INDEX `fk_event_attendees_users_idx` (`user_id` ASC),
  CONSTRAINT `fk_event_attendees_users`
    FOREIGN KEY (`user_id`)
    REFERENCES `users` (`id`)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_event_attendees_events`
    FOREIGN KEY (`event_id`)
    REFERENCES `events` (`id`)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB;


-- -----------------------------------------------------
-- Table `user_interests` (Join Table)
-- Links users to their hobbies of interest (Many-to-Many).
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `user_interests` (
  `user_id` INT UNSIGNED NOT NULL,
  `hobby_id` INT UNSIGNED NOT NULL,
  PRIMARY KEY (`user_id`, `hobby_id`),
  INDEX `fk_user_interests_hobbies_idx` (`hobby_id` ASC),
  INDEX `fk_user_interests_users_idx` (`user_id` ASC),
  CONSTRAINT `fk_user_interests_users`
    FOREIGN KEY (`user_id`)
    REFERENCES `users` (`id`)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_user_interests_hobbies`
    FOREIGN KEY (`hobby_id`)
    REFERENCES `hobbies` (`id`)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB;


-- -----------------------------------------------------
-- Table `event_comments`
-- Stores comments or messages for a specific event.
-- -----------------------------------------------------
CREATE TABLE IF NOT EXISTS `event_comments` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT,
  `text` TEXT NOT NULL,
  `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `event_id` INT UNSIGNED NOT NULL,
  `user_id` INT UNSIGNED NOT NULL,
  PRIMARY KEY (`id`),
  INDEX `fk_event_comments_events_idx` (`event_id` ASC),
  INDEX `fk_event_comments_users_idx` (`user_id` ASC),
  CONSTRAINT `fk_event_comments_events`
    FOREIGN KEY (`event_id`)
    REFERENCES `events` (`id`)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_event_comments_users`
    FOREIGN KEY (`user_id`)
    REFERENCES `users` (`id`)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB;