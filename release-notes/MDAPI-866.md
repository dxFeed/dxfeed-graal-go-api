* **\[MDAPI-866]\[GO]** `schedule.VerifySchedule` and `schedule.VerifyDefaults` (experimental): return the problems of a
  schedule definition and of default schedule data that `FromDefinition` and `SetDefaults` only write to the log, such
  as an unknown property. Nothing is created or changed.
