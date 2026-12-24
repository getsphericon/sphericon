-- +goose Up
-- modify "signup_survey_responses" table
ALTER TABLE "signup_survey_responses" ADD COLUMN "recommended_by" character varying(100) NULL;

-- +goose Down
-- reverse: modify "signup_survey_responses" table
ALTER TABLE "signup_survey_responses" DROP COLUMN "recommended_by";
