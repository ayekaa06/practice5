CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT,
    email TEXT,
    gender TEXT,
    birth_date DATE
);

CREATE TABLE user_friends (
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    friend_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, friend_id),
    CHECK (user_id <> friend_id)
);
INSERT INTO users (name,email,gender,birth_date) VALUES
('Alice','alice@mail.com','female','1998-03-12'),
('Bob','bob@mail.com','male','1997-01-02'),
('John','john@mail.com','male','1996-05-11'),
('Kate','kate@mail.com','female','1999-07-23'),
('Mike','mike@mail.com','male','1995-09-15'),
('Anna','anna@mail.com','female','1998-02-17'),
('Tom','tom@mail.com','male','1997-06-20'),
('Sara','sara@mail.com','female','1994-08-11'),
('Alex','alex@mail.com','male','1993-01-01'),
('Emma','emma@mail.com','female','1996-03-05'),
('David','david@mail.com','male','1992-12-09'),
('Linda','linda@mail.com','female','1991-04-21'),
('Chris','chris@mail.com','male','1990-05-22'),
('Sophia','sophia@mail.com','female','1999-06-30'),
('Daniel','daniel@mail.com','male','1998-11-18'),
('Olivia','olivia@mail.com','female','1997-10-10'),
('James','james@mail.com','male','1995-03-19'),
('Lily','lily@mail.com','female','1996-07-07'),
('Robert','robert@mail.com','male','1994-09-09'),
('Mia','mia@mail.com','female','1993-02-02');

INSERT INTO user_friends VALUES
(1,3),
(1,4),
(1,5),

(2,3),
(2,4),
(2,5),

(3,6),
(4,6),
(5,6);
SELECT * FROM users;