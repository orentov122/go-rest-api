DROP TABLE IF EXISTS tasks;


CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    completed BOOLEN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURENT_TIMESTAMP
    updated_at TIMESTAMP DEFAULT CURENT_TIMESTAMP
);

INSERT INTO tasks (title,description,completed) VALUES
(title:"Изучить GO",description:"Пройти базовый курс",completed:"true")
(title:"Написать REST API",description:"Тут ничего нету",completed:"false")
(title:"Скушать печеньку",description:"Попить молока",completed:"false")

