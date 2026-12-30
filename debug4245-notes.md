# [DEBUG-4245] State of the diagnosis of #4245, stopped on 2026-12-29. Never commit.

Interim: one run of each variant (the starting state twice), nothing reviewed. 8 accounts of 1 a second, 60 Contacts each.

| Run | What differs | Runs a message | Sends a second an account |
| --- | --- | --- | --- |
| base1, a1 | nothing; the queue opens with the sends account after account | 13.10, 13.15 | 0.435, 0.430 |
| mixed1 | the sends of the accounts alternate in the queue | 1.03 | 1.009 |
| turn1 | a deferred send comes back at its turn at 1 a second | 2.99 | 0.815 |
| cool1 | automation_sends fetched every 20 ms, not 100 | 24.02 | 0.466 |
| snooze1 | a deferred send snoozes its job; poll 500 ms | 12.82 | 0.439 |
| prompt1 | snooze1 and fetched every 20 ms | 11.28 | 0.841 |

- Endings of the runs that send nothing: nearly all `deferral/provider_limit` (1,895 of 2,052 sends asked for in base1). "No place" is absent from base1 and a1.
- Reading so far (inference): sends of one account standing together spend its token, and the rest of them run only to be put off.
- Not explained: the ticket has 9.1 to 9.5 runs a message, this harness 13.1. base0 is an earlier form of the harness.
- void-snooze1 was set aside by the agent; its reason is not recorded.

Left to do: `turnprompt1` (cut short), `base2`, `turn2`, two more runs of each deciding variant, the one account of 50 a second, then the options and their price against ADR 0409.
Run one: `internal/app/debug4245.sh <log> DEBUG4245_TURN=1`; the variants are listed at the top of `internal/app/debug4245_test.go`.

## Raw results

### base0
```
variant poll="" snooze="" turn="" accounts=8 people=60 limit=1 answer=20ms
load before 9.96 18.40 19.90, after 21.67 20.02 20.35
45.1 s: 347 runs, 346 of them asked to send, 279 messages, 1.24 runs a message, 0.773 sends a second an account
ending deferral/provider_limit                     71, mean 12ms
ending sent                                       275, mean 919ms
workers busy 5.62 of 8 (by run times), 6.78 (by samples); asked wait min/median/max 1.504s 1.811s 2.31s
a deferred send ran after it was due: 10% 1.436s, median 3.677s, 90% 26.604s, max 30.427s (100)
samples 440: a worker free 28%; free with due jobs river has not made available (scheduled) 18%; free with due jobs not fetched (available) 2%
means: hidden due 2, ready due 105, available not due 0, scheduled not due 3
runs by second  [10 9 9 9 8 9 9 8 8 9 8 11 8 8 7 10 8 10 9 9 8 7 8 10 8 7 12 13 9 10 19 15 6 0 25 0 0 0 0 9 0 0 0 0 4 0]
sends by second [8 8 5 11 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 7 7 6 9 8 7 8 8 8 7 7 6 9 1 8 8 0 0 0 3 1 0 0 0 1 0]
sends by account map[news0@mail.acme.comnews0@mail.acme.comkey-0:35 news1@mail.acme.comnews1@mail.acme.comkey-1:36 news2@mail.acme.comnews2@mail.acme.comkey-2:35 news3@mail.acme.comnews3@mail.acme.comkey-3:35 news4@mail.acme.comnews4@mail.acme.comkey-4:33 news5@mail.acme.comnews5@mail.acme.comkey-5:35 news6@mail.acme.comnews6@mail.acme.comkey-6:35 news7@mail.acme.comnews7@mail.acme.comkey-7:35]
```

### base1
```
order=accounts
runs start in batches: 445, apart median 101ms, of median 5 and at most 8 runs
cooldown=""
variant poll="" snooze="" turn="" accounts=8 people=60 limit=1 answer=20ms
load before 8.02 14.85 18.04, after 4.54 12.04 16.65
45.1 s: 2057 runs, 2052 of them asked to send, 157 messages, 13.10 runs a message, 0.435 sends a second an account
ending deferral/provider_limit                   1895, mean 8ms
ending sent                                       157, mean 973ms
workers busy 3.74 of 8 (by run times), 10.58 (by samples); asked wait min/median/max 1.501s 1.907s 2.5s
a deferred send ran after it was due: 10% 6.499s, median 7.328s, 90% 7.772s, max 8.091s (1572)
samples 444: a worker free 9%; free with due jobs river has not made available (scheduled) 5%; free with due jobs not fetched (available) 4%
means: hidden due 31, ready due 282, available not due 20, scheduled not due 70
runs by second  [67 54 50 58 58 56 57 53 56 52 49 46 48 48 46 39 49 50 47 46 47 37 39 44 48 49 42 43 37 35 39 38 32 40 45 47 38 43 41 37 37 37 46 45 34 3]
sends by second [2 3 2 2 3 3 3 3 3 3 3 3 4 4 3 3 3 3 4 4 4 3 4 4 3 4 3 4 4 4 4 3 4 4 3 4 5 4 4 4 4 4 4 3 5 0]
sends by account map[news0@mail.acme.comnews0@mail.acme.comkey-0:21 news1@mail.acme.comnews1@mail.acme.comkey-1:23 news2@mail.acme.comnews2@mail.acme.comkey-2:23 news3@mail.acme.comnews3@mail.acme.comkey-3:19 news4@mail.acme.comnews4@mail.acme.comkey-4:20 news5@mail.acme.comnews5@mail.acme.comkey-5:18 news6@mail.acme.comnews6@mail.acme.comkey-6:17 news7@mail.acme.comnews7@mail.acme.comkey-7:16]
```

### a1
```
order=accounts
variant poll="" snooze="" turn="" accounts=8 people=60 limit=1 answer=20ms
load before 12.85 18.16 19.62, after 16.51 17.62 19.24
45.1 s: 2038 runs, 2034 of them asked to send, 155 messages, 13.15 runs a message, 0.430 sends a second an account
ending deferral/provider_limit                   1879, mean 13ms
ending sent                                       155, mean 989ms
workers busy 3.93 of 8 (by run times), 10.30 (by samples); asked wait min/median/max 1.501s 1.9s 2.496s
a deferred send ran after it was due: 10% 6.768s, median 7.302s, 90% 7.761s, max 8.17s (1554)
samples 438: a worker free 13%; free with due jobs river has not made available (scheduled) 6%; free with due jobs not fetched (available) 7%
means: hidden due 33, ready due 284, available not due 18, scheduled not due 70
runs by second  [66 45 57 53 59 57 51 57 55 48 48 44 41 46 49 48 45 47 48 46 45 41 47 46 47 44 48 47 39 40 35 47 44 32 37 40 38 36 36 39 42 37 43 36 34 4]
sends by second [2 2 3 2 3 3 3 3 3 3 3 4 3 3 3 3 4 3 4 3 3 4 3 4 4 3 3 4 3 4 4 4 4 3 4 4 4 4 4 4 4 4 4 4 4 1]
sends by account map[news0@mail.acme.comnews0@mail.acme.comkey-0:22 news1@mail.acme.comnews1@mail.acme.comkey-1:19 news2@mail.acme.comnews2@mail.acme.comkey-2:19 news3@mail.acme.comnews3@mail.acme.comkey-3:21 news4@mail.acme.comnews4@mail.acme.comkey-4:20 news5@mail.acme.comnews5@mail.acme.comkey-5:19 news6@mail.acme.comnews6@mail.acme.comkey-6:18 news7@mail.acme.comnews7@mail.acme.comkey-7:17]
```

### cool1
```
order=accounts
runs start in batches: 950, apart median 20ms, of median 4 and at most 8 runs
cooldown="20ms"
variant poll="" snooze="" turn="" accounts=8 people=60 limit=1 answer=20ms
load before 4.48 11.43 16.30, after 4.38 9.90 15.28
45.0 s: 4036 runs, 4036 of them asked to send, 168 messages, 24.02 runs a message, 0.466 sends a second an account
ending deferral/provider_limit                   3868, mean 4ms
ending sent                                       168, mean 573ms
workers busy 2.49 of 8 (by run times), 13.98 (by samples); asked wait min/median/max 1.51s 1.817s 2.476s
a deferred send ran after it was due: 10% 580ms, median 2.968s, 90% 3.041s, max 3.315s (3556)
samples 446: a worker free 55%; free with due jobs river has not made available (scheduled) 53%; free with due jobs not fetched (available) 1%
means: hidden due 144, ready due 77, available not due 5, scheduled not due 163
runs by second  [250 211 133 208 142 0 0 121 180 147 0 0 118 199 112 0 0 117 194 101 0 0 113 186 95 0 0 116 186 75 0 0 116 179 65 0 0 108 176 60 0 0 111 173 44 0]
sends by second [5 8 6 6 5 2 0 3 6 6 3 1 3 7 5 2 0 3 7 5 3 0 3 7 5 2 0 3 7 5 2 0 3 7 5 1 0 3 7 5 1 0 3 7 5 1]
sends by account map[news0@mail.acme.comnews0@mail.acme.comkey-0:20 news1@mail.acme.comnews1@mail.acme.comkey-1:21 news2@mail.acme.comnews2@mail.acme.comkey-2:20 news3@mail.acme.comnews3@mail.acme.comkey-3:20 news4@mail.acme.comnews4@mail.acme.comkey-4:20 news5@mail.acme.comnews5@mail.acme.comkey-5:22 news6@mail.acme.comnews6@mail.acme.comkey-6:25 news7@mail.acme.comnews7@mail.acme.comkey-7:20]
```

### turn1
```
order=accounts
runs start in batches: 267, apart median 101ms, of median 3 and at most 8 runs
cooldown=""
variant poll="" snooze="" turn="1" accounts=8 people=60 limit=1 answer=20ms
load before 5.90 9.80 15.06, after 2.70 7.81 13.80
45.1 s: 878 runs, 870 of them asked to send, 294 messages, 2.99 runs a message, 0.815 sends a second an account
ending deferral/provider/no place                   7, mean 485ms
ending deferral/provider_limit                    569, mean 9ms
ending sent                                       294, mean 834ms
workers busy 5.63 of 8 (by run times), 8.82 (by samples); asked wait min/median/max 350ms 1.901s 2.5s
a deferred send ran after it was due: 10% 449ms, median 971ms, 90% 2.156s, max 7.36s (390)
samples 445: a worker free 17%; free with due jobs river has not made available (scheduled) 15%; free with due jobs not fetched (available) 2%
means: hidden due 3, ready due 52, available not due 20, scheduled not due 264
runs by second  [67 55 55 57 58 56 57 57 41 9 10 12 11 12 12 10 10 11 11 11 14 9 10 10 11 12 13 10 8 14 13 9 0 0 24 13 7 0 0 17 19 11 11 7 6 0]
sends by second [2 3 3 2 2 3 3 3 7 8 8 7 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 7 0 8 8 8 5 0 5 10 8 8 8 8 0]
sends by account map[news0@mail.acme.comnews0@mail.acme.comkey-0:38 news1@mail.acme.comnews1@mail.acme.comkey-1:38 news2@mail.acme.comnews2@mail.acme.comkey-2:38 news3@mail.acme.comnews3@mail.acme.comkey-3:36 news4@mail.acme.comnews4@mail.acme.comkey-4:37 news5@mail.acme.comnews5@mail.acme.comkey-5:37 news6@mail.acme.comnews6@mail.acme.comkey-6:35 news7@mail.acme.comnews7@mail.acme.comkey-7:35]
```

### void-snooze1
```
order=accounts
runs start in batches: 426, apart median 101ms, of median 5 and at most 8 runs
cooldown=""
variant poll="500ms" snooze="1" turn="" accounts=8 people=60 limit=1 answer=20ms
load before 2.41 7.42 13.52, after 3.78 6.64 12.64
45.1 s: 2015 runs, 2011 of them asked to send, 157 messages, 12.83 runs a message, 0.435 sends a second an account
ending deferral/provider_limit                   1854, mean 9ms
ending sent                                       157, mean 947ms
workers busy 3.67 of 8 (by run times), 10.81 (by samples); asked wait min/median/max 1.501s 1.901s 2.5s
a deferred send ran after it was due: 10% 6.535s, median 7.218s, 90% 8.921s, max 9.31s (1531)
samples 426: a worker free 9%; free with due jobs river has not made available (scheduled) 0%; free with due jobs not fetched (available) 9%
means: hidden due 0, ready due 319, available not due 78, scheduled not due 0
runs by second  [67 55 55 57 58 56 52 57 57 44 41 44 47 44 45 50 50 47 44 47 46 44 25 0 36 40 43 43 47 46 48 38 42 47 46 48 41 31 31 38 40 41 47 40 43 3]
sends by second [2 3 3 2 2 3 3 3 3 4 5 4 4 3 3 3 3 4 4 3 3 3 3 0 5 3 4 4 4 4 3 4 3 3 4 4 4 5 5 4 5 4 3 4 4 1]
sends by account map[news0@mail.acme.comnews0@mail.acme.comkey-0:21 news1@mail.acme.comnews1@mail.acme.comkey-1:21 news2@mail.acme.comnews2@mail.acme.comkey-2:19 news3@mail.acme.comnews3@mail.acme.comkey-3:21 news4@mail.acme.comnews4@mail.acme.comkey-4:20 news5@mail.acme.comnews5@mail.acme.comkey-5:18 news6@mail.acme.comnews6@mail.acme.comkey-6:19 news7@mail.acme.comnews7@mail.acme.comkey-7:18]
```

### mixed1
```
order=mixed
runs start in batches: 89, apart median 102ms, of median 4 and at most 8 runs
cooldown=""
variant poll="" snooze="" turn="" accounts=8 people=60 limit=1 answer=20ms
load before 44.33 34.26 23.93, after 13.20 26.75 21.99
45.1 s: 374 runs, 366 of them asked to send, 364 messages, 1.03 runs a message, 1.009 sends a second an account
ending deferral/provider/no place                   4, mean 21ms
ending deferral/provider_limit                      2, mean 5ms
ending sent                                       360, mean 930ms
workers busy 7.43 of 8 (by run times), 8.87 (by samples); asked wait min/median/max 350ms 350ms 1.815s
a deferred send ran after it was due: 10% 0s, median 0s, 90% 0s, max 0s (0)
samples 447: a worker free 0%; free with due jobs river has not made available (scheduled) 0%; free with due jobs not fetched (available) 0%
means: hidden due 0, ready due 289, available not due 0, scheduled not due 0
runs by second  [22 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 0 0]
sends by second [8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 8 4]
sends by account map[news0@mail.acme.comnews0@mail.acme.comkey-0:46 news1@mail.acme.comnews1@mail.acme.comkey-1:45 news2@mail.acme.comnews2@mail.acme.comkey-2:46 news3@mail.acme.comnews3@mail.acme.comkey-3:45 news4@mail.acme.comnews4@mail.acme.comkey-4:45 news5@mail.acme.comnews5@mail.acme.comkey-5:45 news6@mail.acme.comnews6@mail.acme.comkey-6:46 news7@mail.acme.comnews7@mail.acme.comkey-7:46]
```

### snooze1
```
order=accounts
runs start in batches: 446, apart median 100ms, of median 5 and at most 8 runs
cooldown=""
variant poll="500ms" snooze="1" turn="" accounts=8 people=60 limit=1 answer=20ms
load before 4.62 18.25 20.02, after 3.69 14.79 18.54
45.0 s: 2025 runs, 2020 of them asked to send, 158 messages, 12.82 runs a message, 0.439 sends a second an account
ending deferral/provider_limit                   1862, mean 7ms
ending sent                                       158, mean 992ms
workers busy 3.78 of 8 (by run times), 10.58 (by samples); asked wait min/median/max 1.501s 1.9s 2.5s
a deferred send ran after it was due: 10% 6.584s, median 7.369s, 90% 7.971s, max 8.323s (1540)
samples 446: a worker free 8%; free with due jobs river has not made available (scheduled) 0%; free with due jobs not fetched (available) 8%
means: hidden due 0, ready due 316, available not due 82, scheduled not due 0
runs by second  [67 54 56 57 54 57 57 57 57 50 41 45 50 48 44 47 47 49 48 48 37 42 50 41 43 35 32 43 42 42 35 40 45 43 43 40 43 35 34 36 41 35 42 35 33 0]
sends by second [2 3 3 2 2 3 3 3 3 3 3 4 4 4 3 3 3 3 4 4 3 4 3 3 4 4 4 4 4 4 3 4 4 3 4 4 5 4 4 4 4 4 4 3 5 0]
sends by account map[news0@mail.acme.comnews0@mail.acme.comkey-0:22 news1@mail.acme.comnews1@mail.acme.comkey-1:21 news2@mail.acme.comnews2@mail.acme.comkey-2:19 news3@mail.acme.comnews3@mail.acme.comkey-3:20 news4@mail.acme.comnews4@mail.acme.comkey-4:21 news5@mail.acme.comnews5@mail.acme.comkey-5:19 news6@mail.acme.comnews6@mail.acme.comkey-6:18 news7@mail.acme.comnews7@mail.acme.comkey-7:18]
```

### prompt1
```
order=accounts
runs start in batches: 1696, apart median 21ms, of median 2 and at most 9 runs
cooldown="20ms"
variant poll="500ms" snooze="1" turn="" accounts=8 people=60 limit=1 answer=20ms
load before 8.75 14.60 18.29, after 14.35 14.70 17.96
45.0 s: 3418 runs, 3412 of them asked to send, 303 messages, 11.28 runs a message, 0.841 sends a second an account
ending deferral/provider_limit                   3109, mean 9ms
ending sent                                       303, mean 919ms
workers busy 6.80 of 8 (by run times), 17.02 (by samples); asked wait min/median/max 1.501s 1.845s 2.5s
a deferred send ran after it was due: 10% 732ms, median 2.722s, 90% 4.302s, max 5.052s (2932)
samples 443: a worker free 1%; free with due jobs river has not made available (scheduled) 0%; free with due jobs not fetched (available) 1%
means: hidden due 0, ready due 185, available not due 133, scheduled not due 0
runs by second  [237 191 193 142 97 125 125 128 119 97 75 104 67 90 55 60 89 74 44 71 26 58 37 72 49 52 71 48 43 69 47 44 41 51 47 49 38 33 71 52 51 35 69 43 31 2]
sends by second [4 8 7 5 6 7 7 7 7 7 6 6 7 7 7 6 6 5 7 5 7 7 7 6 6 7 7 7 7 5 9 6 7 6 8 6 8 7 7 8 7 8 7 8 7 1]
sends by account map[news0@mail.acme.comnews0@mail.acme.comkey-0:39 news1@mail.acme.comnews1@mail.acme.comkey-1:43 news2@mail.acme.comnews2@mail.acme.comkey-2:40 news3@mail.acme.comnews3@mail.acme.comkey-3:35 news4@mail.acme.comnews4@mail.acme.comkey-4:38 news5@mail.acme.comnews5@mail.acme.comkey-5:37 news6@mail.acme.comnews6@mail.acme.comkey-6:37 news7@mail.acme.comnews7@mail.acme.comkey-7:34]
```
