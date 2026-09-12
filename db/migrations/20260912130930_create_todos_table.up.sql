-- 000002_create_todos_table.up.sql
CREATE TABLE todos (
  id INT NOT NULL AUTO_INCREMENT,
  description TEXT NOT NULL,
  is_completed BOOLEAN NOT NULL DEFAULT FALSE,
  user_id INT NOT NULL,
  
  PRIMARY KEY (id),
  CONSTRAINT fk_todos_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE = InnoDB;