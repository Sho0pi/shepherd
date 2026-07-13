# Shepherd

shepherd is here to utilize ai agents to the max.

> Now a days when u have a project u need to ask ur agent to solve some issue
> then prompt aprove test and check.

The shepherd philpsophy is that agents are just workers in my company.

The goal is simple:

shepherd gets a repo -> check the issues -> give the issues to subagent (create
the sub agents and make them do the tasks) -> agent solve the issue (working in
a new worktree) -> test and verify locally -> create a new pr and push

---

shepherd works by configuration - locally or cli. - max workers/employees - max
token use - max issues

The flow should be something like:

1. read the issues and assign issues to agent
2. for each agent create a new herdr panel?
3. agent is assign to worktree and solve the issue
4. agent test it locally (he knows there are other agents exists so if he try to
   launch dev env. he suppose to know there is a chance dev exists)
5. run the ci/cd locally
6. push + create documentad pr etc
7. loop and repeat

---

This is my main idea

Ultimetly the code is functional kinda like pipes in shell script:

```
list-issues | sort | top 5 | assign agnets | ci/cd flow etc...
```

I took insperation from here: https://github.com/kunchenguid/firstmate

I want it to be:

- Fully integrated with Herdr - launch if from herdr. if launched outside will
  create a new herdr session with the traget project: shepherd new (inside gocat
  folder repo) -> create a new herdr session named gocat-shepherd
- Use github cli to read issues create prs etc
- Have a reviwer agent - Important thing to notes - in the future we will have
  support to mulitple differnet agents and llms

---

MVP should be:

Create a simple private repo with 3 issues.

1. create simple readme
2. add a ci/cd for python testing - make the agent ask the user for what verison
   of python (to test the stoping and continue of herdr)
3. add a badge if the ci cd is passing to the reame - blocked by issue 1 and 2

then when i run shepherd it will start working on the issues 1 + 2 will create a
new panel with the agent will create new worktree, test, comit and create a new
pr. then a reviewer agent will review and reply with a verdict score about the
pr. then Human-in-loop i will approve. after both issue 1+2 are approved and
merged. issue number 3 will be added to the pull and will executed as well in
the same loop

---

ask me quesstions. challange my believes. and see how we can implmenet it
without using api or anything just simple claude/pi/or codex commands

take insperation from this repo: https://github.com/kunchenguid/firstmate

link to herdr docs: https://herdr.dev/docs/cli-reference/

ask me questions lets plan this super hard and make it great.

---

brake it to few steps:

1. onboarding - when u launch shepherd show some cute ascii art of the logo with
   a brief about the repo and the open issues
2. deligate to 1 sub agent and solve the issue
3. continue from here im trusting you with the planning

---

Tools to use:

I think ultimetly it will be mostly shell scripts and skills but im not sure we
need to plan how we gonna setup teh intergration. (the firstmate bascilally ask
you to open claude inside of it)
