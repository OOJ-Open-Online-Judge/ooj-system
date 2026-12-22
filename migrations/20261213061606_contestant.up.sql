CREATE TABLE "contestant"(
    "handle" VARCHAR(255) NOT NULL,
    "email" VARCHAR(255) NOT NULL,
    "password" VARCHAR(255) NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "country" VARCHAR(255) NULL,
    "university" VARCHAR(255) NULL,
    "city" VARCHAR(255) NULL
    "rating" SMALLINT NOT NULL DEFAULT 1500,
    "email_verified" BOOLEAN NOT NULL DEFAULT FALSE,
);

ALTER TABLE "contestant" ADD PRIMARY KEY("handle");
ALTER TABLE "contestant" ADD CONSTRAINT "contestant_email_unique" UNIQUE("email");
ALTER TABLE "contestant" ADD CONSTRAINT "contestant_skill_level_foreign" FOREIGN KEY("skill_level") REFERENCES "contestant_skill_level"("id");