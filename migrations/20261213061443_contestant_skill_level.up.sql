CREATE TABLE "contestant_skill_level"(
    "id" SMALLINT NOT NULL,
    "display_name" VARCHAR(255) NOT NULL,
    "rating_lower_bound" SMALLINT NOT NULL,
    "red" SMALLINT NOT NULL,
    "green" SMALLINT NOT NULL,
    "blue" SMALLINT NOT NULL
);

ALTER TABLE "contestant_skill_level" ADD PRIMARY KEY("id");