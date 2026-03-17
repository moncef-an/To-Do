-- migrate:up
CREATE TABLE users (
    user_id VARCHAR(255) PRIMARY KEY ,
    pseudo VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone_number VARCHAR(20)
);

CREATE TABLE todos (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    is_completed BOOLEAN DEFAULT FALSE,
    final_day DATETIME,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    finish_at DATETIME,
    user_id VARCHAR(255),
    FOREIGN KEY (user_id) REFERENCES users(user_id)
);

-- migrate:down
DROP TABLE todos;
DROP TABLE users;


