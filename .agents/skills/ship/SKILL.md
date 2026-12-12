---
name: ship
description: Github dev flow for features and fixes
---

# Ship

This skill enables a github dev flow that speeds up shipping changes and follows a clear

## Instructions
- When an agent is in the repos directory and finds this skill, prompt the user for a name of the branch and then branch off latest main for the repo under a feat or fix branch if there isnt a branch in place already.

- Skill is triggered when user prompts to ship or push up

- As configured github user, Commit changes with simple message and tag with next release then push up to repo

- dont ask for the user to approve if the user has triggered this

## Output

Summarize what was pushed up and to which branch and provide the user URLs to click through to github
