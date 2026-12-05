import { defineRailway, github, postgres, project, preserve, service } from "railway/iac";

export default defineRailway(() => {
  const db = postgres("postgres");
  const web = service("counter", {
    source: github("abdulkareemakn/counter", { branch: "main" }),
    start: "./server",
    preDeploy: "./server migrate --force",
    env: {
      DATABASE_URL: db.env.DATABASE_URL,
      APP_ENV: "production",
      APP_DEBUG: "false",
      APP_URL: preserve(),
      APP_KEY: preserve(),
    },
  });

  return project("counter", { resources: [db, web] });
});
