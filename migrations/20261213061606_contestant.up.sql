CREATE TABLE "contestant"(
    "handle" VARCHAR(255) NOT NULL,
    "email" VARCHAR(255) NOT NULL,
    "name" VARCHAR(255) NOT NULL,
    "rating" SMALLINT NOT NULL DEFAULT 1500,
    "skill_level" SMALLINT NOT NULL,
    "email_verified" BOOLEAN NOT NULL,
    "country" VARCHAR(255) NULL,
    "city" VARCHAR(255) NULL,
    "university" VARCHAR(255) NULL,
    "created_at" TIMESTAMP(0) WITHOUT TIME ZONE NOT NULL,
    "updated_at" TIMESTAMP(0) WITHOUT TIME ZONE NOT NULL
);

ALTER TABLE "contestant" ADD PRIMARY KEY("handle");
ALTER TABLE "contestant" ADD CONSTRAINT "contestant_email_unique" UNIQUE("email");
ALTER TABLE "contestant" ADD CONSTRAINT "contestant_skill_level_foreign" FOREIGN KEY("skill_level") REFERENCES "contestant_skill_level"("id");