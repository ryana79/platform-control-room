# Contributing

Describe the expected behavior and the smallest reproducible example in an issue. Keep each pull request focused on one change.

## Verification and releases

Run `cd backend && python -m pytest -q` from the repository root after installing the documented dependencies. Include a regression test for changed behavior. For this project, review policy acceptance and rejection, file generation and the isolated recovery benchmark. Use synthetic inputs and omit credentials and customer records from issues.

For a milestone, wait for relevant checks on the exact commit. Compare it with the last tag, document the user-visible change, include reproduction steps and list known limitations. Choose the next unused semantic version according to compatibility. Keep deployment separate from tagging. If a rollout fails, restore the previous working deployment and document the fix in a new patch.
