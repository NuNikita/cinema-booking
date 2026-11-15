CREATE TABLE halls (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE seats (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    hall_id BIGINT NOT NULL REFERENCES halls(id),
    row_number INTEGER NOT NULL CHECK ( row_number > 0 ),
    seat_number INTEGER NOT NULL CHECK ( seat_number > 0 ),
    UNIQUE (hall_id, row_number, seat_number)
);