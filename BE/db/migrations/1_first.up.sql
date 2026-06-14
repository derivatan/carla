CREATE TYPE order_status AS ENUM ('COMPLETED', 'CANCELLED', 'RETURNED');

CREATE TABLE vehicle
(
    vehicle_id char(20) PRIMARY KEY,
    make       text     NOT NULL,
    model      text     NOT NULL,
    version    text,
    color      text,
    model_year smallint NOT NULL
);

CREATE TABLE "order"
(
    order_id           char(20) PRIMARY KEY,
    vehicle_id         char(20)     NOT NULL REFERENCES vehicle (vehicle_id),
    order_date         timestamptz  NOT NULL,
    status             order_status NOT NULL,
    price              integer      NOT NULL,
    mileage_kilometers integer
);

CREATE INDEX idx_order_vehicle ON "order" (vehicle_id);
CREATE INDEX idx_order_date ON "order" (order_date);
CREATE INDEX idx_order_status ON "order" (status);
