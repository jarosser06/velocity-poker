# Velocity Poker

## The Goal
Use AI augmentation tools strategically to make aggressive bids you can actually deliver on. Build and share tools that make the whole team faster. High standards, lazy execution.

## Bidding Rules
1. Tasks are sized using t-shirt methodology (S, M, L, XL, XXL)
2. **Team must agree on the t-shirt size before any bidding begins**
3. Team members bid how many 4-hour blocks they think it will take
4. Minimum bid: 1 block
5. Bids are locked once made - no changes

## Overview
Team members bid on how quickly they can complete tasks, then compete to deliver on time or beat their estimates using AI augmentation tools.

## Scoring Formula
**Points = (T-shirt Size)² × (Scope Multiplier) ÷ (Blocks Bid)**

Where:
- **T-shirt Size Values:**
  - S = 1
  - M = 2  
  - L = 3
  - XL = 4
  - XXL = 5
- **Blocks:** Time increments (see Block Duration below)
- **Scope Multiplier:** Team constant based on operating level
  - Tasks = 1x multiplier
  - Stories = 2x multiplier  
  - Epics = 4x multiplier

**Why we square the t-shirt size:** Squaring creates exponentially higher rewards for taking on larger, more complex tasks. This prevents everyone from just cherry-picking small tasks and encourages people to tackle the challenging work that moves the project forward.

## Block Duration
Choose a sane default like 4 hours per block to start. Over time, as the team develops better workflows, tooling, and established automation, you should feel comfortable lowering the number of hours each block represents. 

**Example progression:** Team starts with 4-hour blocks → after 2-3 months of automation building → reduces to 3-hour blocks → after 6 months → operates at 2-hour blocks.

## Scope Evolution
As your team's capabilities grow, you should also expand the scope of what gets sized with t-shirt methodology. The goal is to scale up the unit of work while maintaining the same block structure:

**Examples of scope progression:**
- **Months 1-3:** T-shirt sizes represent individual tasks ("implement user login validation")
- **Months 4-8:** T-shirt sizes represent whole stories ("build complete user authentication flow") 
- **Months 9+:** T-shirt sizes represent entire epics ("deliver full user management system")

## Understanding Score as Velocity Metric
Your team's average weekly score provides a direct measurement of delivery capability:

**Example team progression:**
```
Average Points/Week
      
140 ┤                               ●
    │                           ╭───╯
120 ┤                       ●───╯
    │                   ╭───╯
100 ┤               ●───╯
    │           ╭───╯
 80 ┤       ●───╯
    │   ╭───╯
 60 ┤●──╯
    │
 40 ┤
    └┬────┬────┬────┬────┬────┬──
     1    3    6    9   12   15  Months

Month 1-3:  Tasks (1x), 4-hour blocks
Month 6-9:  Stories (2x), 3-hour blocks  
Month 12+:  Epics (4x), 2-hour blocks
```

The score increase reflects the team's ability to deliver larger scope work in compressed timeframes. An epic that would have taken months in Month 1 might be completed in 1-2 blocks by Month 12.

## Task Selection
Tasks are selected via round robin, with selection order determined by previous week's performance:
- **Week 1:** Random selection order (draw numbers from hat or equivalent)
- **Subsequent weeks:** Previous week's winner picks first, then second place, etc.
- Last place picks last

Team reviews all available work together, then selection proceeds in order.

## Capacity Limits
Team members cannot select tasks that exceed their weekly capacity based on current block duration:
- **Example with 4-hour blocks:** 5-day week = 10 blocks maximum (2 blocks per day)
- Must consider total blocks bid when selecting multiple tasks

## Game Winner
- **Weekly winner:** Highest points for that week determines next week's selection order
- **Overall game winner:** Highest cumulative points across all project weeks

## Scoring Examples
**Medium Task (M = 2) at Task-level (1x multiplier):**
- Bid 1 block = 2² × 1 ÷ 1 = **4 points**
- Bid 2 blocks = 2² × 1 ÷ 2 = **2 points**

**Medium Story (M = 2) at Story-level (2x multiplier):**
- Bid 1 block = 2² × 2 ÷ 1 = **8 points**
- Bid 2 blocks = 2² × 2 ÷ 2 = **4 points**

**XL Task vs XL Story comparison:**
- XL Task: 4² × 1 ÷ 2 = **8 points**
- XL Story: 4² × 2 ÷ 2 = **16 points**

The higher scores for story and epic-level work reflect the exponentially greater business value delivered. Teams consistently scoring 200+ points per week are operating at a fundamentally different capability level than teams scoring 50 points per week.

## Winning Conditions
- **Hit your bid (or beat it):** Earn full points = (T-shirt Size)² ÷ (Blocks Bid)
- **Miss your bid:** (T-shirt Size) points minus 1 point per block missed (minimum 0 points)
- **Blocks missed calculation:** Any time over bid rounds up to next full block (1 hour over = 1 block missed)

## Quality Requirements
All deliverables must pass defined acceptance criteria. No points awarded for incomplete or substandard work, regardless of speed.

## Force Multiplier Bonuses
- **Autonomous automation** (runs without human intervention): 25 bonus points
- **Human-in-loop automation** (tooling that speeds up manual work): 10 bonus points
- **Qualification:** Must be used by at least one other team member to earn bonus. Tools must be generalizable, well-documented, and reliable enough for teammates to actually adopt and trust.

## Transparency Rule
All processes, tooling, AI workflows, and automation must be shared with the team. No hoarding of techniques or tools - everyone benefits when someone discovers a better approach. 

During task sizing discussions, team members should share their approach and explain any automation or processes they plan to use if they believe a task is mis-sized. Hiding knowledge to gain competitive advantage undermines the goal of team-wide capability building.