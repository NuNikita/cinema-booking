CREATE TABLE bookings (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL CHECK (user_id > 0),
    session_id BIGINT NOT NULL CHECK (session_id > 0),
    seat_id BIGINT NOT NULL CHECK (seat_id > 0),
    status TEXT NOT NULL DEFAULT 'confirmed' CHECK (status IN ('confirmed', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX bookings_confirmed_session_seat_idx
    ON bookings (session_id, seat_id) WHERE status = 'confirmed';
