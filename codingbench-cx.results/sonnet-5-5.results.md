# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-sonnet-5-5
Recorded: 2026-11-29 19:30 UTC
Runs per task: 3, a task counts as solved when 2 of them solve it
Cost: $1.8884 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 5 | 37825 | 3433 | 1709 | 576 | 83.844 | 69.446 | 9768.235 | 1021.817 | 11.6 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 2 | yes | 4 | 5 | 37852 | 3338 | 1695 | 518 | 50.281 | 37.664 | 8449.677 | 860.359 | 9.8 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 3 | yes | 4 | 5 | 37839 | 3357 | 1688 | 537 | 54.047 | 31.476 | 9219.102 | 772.090 | 10.2 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 26936 | 2099 | 679 | 238 | 27.813 | 15.230 | 3456.596 | 506.568 | 4.2 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 26936 | 2085 | 679 | 234 | 28.990 | 17.152 | 3188.417 | 530.114 | 3.9 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 26936 | 2083 | 679 | 234 | 27.825 | 15.258 | 3293.840 | 512.137 | 4.0 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27737 | 3552 | 1020 | 461 | 28.557 | 24.628 | 4746.294 | 1114.737 | 6.1 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27737 | 3552 | 1020 | 449 | 83.063 | 33.755 | 5362.254 | 1143.433 | 7.0 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27737 | 3504 | 1020 | 432 | 54.981 | 40.917 | 5346.414 | 1096.204 | 6.9 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27132 | 2141 | 753 | 262 | 68.155 | 23.716 | 4200.303 | 1049.686 | 6.0 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27132 | 2257 | 753 | 299 | 76.120 | 24.883 | 4016.782 | 781.343 | 5.3 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27132 | 2257 | 753 | 299 | 40.935 | 25.784 | 3608.060 | 812.479 | 4.7 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27256 | 2326 | 835 | 336 | 39.250 | 28.739 | 4304.496 | 627.464 | 5.2 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27250 | 2356 | 834 | 353 | 40.099 | 24.685 | 4171.926 | 560.354 | 5.0 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27253 | 2314 | 834 | 346 | 40.079 | 16.915 | 4112.464 | 493.312 | 4.9 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 3 | 4 | 29816 | 5150 | 1986 | 1070 | 25.246 | 23.613 | 8847.136 | 745.349 | 9.8 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 2 | yes | 3 | 5 | 29850 | 6028 | 2060 | 1124 | 34.041 | 35.360 | 9062.933 | 758.245 | 10.1 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 3 | yes | 3 | 4 | 29816 | 5029 | 1986 | 1035 | 37.086 | 44.541 | 8510.528 | 1352.570 | 10.2 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | no | 5 | 4 | 48007 | 12542 | 1887 | 1853 | 62.533 | 68.456 | 18290.908 | 1176.044 | 19.8 s | not solved: cx table.cx failed: error: table.cx:7:4 str.print was renamed to string.PrintLine in language version 2611200002, import "sys/string" error: table.cx:10:3 str.print was renamed to string.PrintLine in language version 2611200002, import "sys/string" error: table.cx:12:4 str.print was renamed to string.PrintLine in language version 2611200002, import "sys/string" |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 2 | no | 4 | 4 | 38526 | 9457 | 1696 | 1328 | 36.494 | 41.512 | 11812.942 | 822.335 | 12.9 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 3 | no | 4 | 4 | 38000 | 10213 | 1626 | 1555 | 36.024 | 41.844 | 14541.991 | 853.684 | 15.6 s | not solved: cx table.cx printed 'd | d
d | d
d | d
d | d
d | d
d | d
d | d
d | d
d | d
d | d', want ' 1 |   1
 2 |   4
 3 |   9
 4 |  16
 5 |  25
 6 |  36
 7 |  49
 8 |  64
 9 |  81
10 | 100' |
d | d
d | d
d | d
d | d
d | d
d | d
d | d
d | d
d | d', want ' 1 |   1
 2 |   4
 3 |   9
 4 |  16
 5 |  25
 6 |  36
 7 |  49
 8 |  64
 9 |  81
10 | 100' |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 27419 | 4146 | 835 | 336 | 26.169 | 21.611 | 5912.951 | 584.697 | 6.7 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 2 | yes | 3 | 2 | 27419 | 4154 | 835 | 331 | 37.275 | 26.299 | 6248.077 | 536.549 | 7.0 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 3 | yes | 3 | 2 | 27419 | 4175 | 835 | 335 | 33.526 | 18.444 | 5563.255 | 558.971 | 6.3 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 5 | 29448 | 5350 | 1836 | 817 | 25.889 | 25.818 | 7140.369 | 668.605 | 8.0 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 2 | yes | 4 | 4 | 39024 | 4609 | 2286 | 679 | 49.936 | 35.986 | 7002.100 | 796.368 | 8.1 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 3 | yes | 4 | 4 | 39024 | 4612 | 2286 | 682 | 38.045 | 21.982 | 6593.451 | 887.737 | 7.7 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | yes | 4 | 5 | 39010 | 8430 | 2051 | 1321 | 43.637 | 38.832 | 13746.506 | 1126.450 | 15.2 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 2 | yes | 4 | 4 | 38585 | 6870 | 1829 | 1116 | 41.275 | 29.643 | 12531.938 | 821.384 | 13.6 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 3 | yes | 4 | 4 | 38606 | 7449 | 1837 | 1279 | 36.604 | 30.258 | 14835.219 | 757.786 | 15.8 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | yes | 4 | 3 | 37640 | 10486 | 1359 | 1275 | 41.295 | 54.412 | 14840.198 | 1594.219 | 16.8 s |  |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 2 | no | 4 | 4 | 38662 | 8656 | 1836 | 1365 | 59.089 | 52.733 | 17798.539 | 828.394 | 19.1 s | not solved: cx squares.cx failed: error: squares.cx:7:10 str.concat was renamed to string.Concatenation in language version 2611200002, import "sys/string" error: squares.cx:9:9 str.concat was renamed to string.Concatenation in language version 2611200002, import "sys/string" |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 3 | no | 4 | 3 | 37831 | 8160 | 1406 | 1159 | 37.055 | 42.893 | 13238.533 | 799.384 | 14.3 s | not solved: cx squares.cx failed: error: squares.cx:4:10 struct 'string' not found in package 'main' error: squares.cx:7:10 str.concat was renamed to string.Concatenation in language version 2611200002, import "sys/string" error: squares.cx:9:9 str.concat was renamed to string.Concatenation in language version 2611200002, import "sys/string" |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 27792 | 3356 | 1081 | 368 | 32.453 | 21.604 | 5433.394 | 534.070 | 6.2 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 3 | 27674 | 2352 | 1059 | 356 | 27.794 | 14.750 | 5781.076 | 504.821 | 6.5 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 27792 | 3412 | 1081 | 393 | 26.431 | 17.355 | 5574.052 | 519.684 | 6.3 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 2 | 27109 | 2285 | 729 | 282 | 25.996 | 13.147 | 3261.845 | 532.806 | 4.0 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 2 | 27109 | 2336 | 729 | 299 | 26.363 | 16.125 | 3822.806 | 505.906 | 4.5 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 2 | 27109 | 2331 | 729 | 301 | 25.971 | 16.475 | 3921.907 | 520.166 | 4.7 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 38781 | 4737 | 2148 | 705 | 45.674 | 27.025 | 7048.482 | 776.312 | 8.1 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 2 | yes | 4 | 5 | 38781 | 4846 | 2148 | 738 | 36.945 | 22.672 | 6791.270 | 726.577 | 7.8 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 3 | yes | 4 | 5 | 38781 | 4953 | 2148 | 789 | 34.557 | 26.298 | 6943.978 | 748.337 | 7.9 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 4 | 28398 | 6284 | 1312 | 756 | 28.337 | 25.005 | 9120.389 | 558.661 | 9.9 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 4 | 28364 | 6201 | 1300 | 718 | 25.969 | 25.366 | 10878.912 | 567.716 | 11.7 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 4 | 28390 | 6365 | 1309 | 770 | 25.530 | 25.261 | 10801.492 | 563.327 | 11.6 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 4 | 7 | 42789 | 6636 | 3841 | 1130 | 35.553 | 32.527 | 8915.404 | 930.318 | 10.1 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 2 | yes | 3 | 6 | 30823 | 6121 | 2363 | 1107 | 27.081 | 26.863 | 8155.819 | 692.100 | 9.1 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 3 | yes | 4 | 7 | 42789 | 6755 | 3841 | 1157 | 32.661 | 34.537 | 9165.531 | 920.608 | 10.3 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 31351 | 4391 | 2732 | 777 | 29.058 | 25.252 | 6783.378 | 617.716 | 7.6 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 2 | yes | 3 | 4 | 31351 | 4208 | 2732 | 704 | 29.085 | 18.636 | 6277.139 | 611.462 | 7.1 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 3 | yes | 3 | 5 | 31463 | 4151 | 2864 | 744 | 24.491 | 22.145 | 6663.662 | 647.574 | 7.5 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 28245 | 2451 | 1230 | 361 | 27.428 | 13.051 | 4356.844 | 550.214 | 5.1 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 28245 | 2504 | 1230 | 398 | 26.326 | 14.552 | 4586.063 | 530.515 | 5.3 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 28245 | 2489 | 1230 | 375 | 27.815 | 15.198 | 4572.876 | 513.783 | 5.3 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 29010 | 4718 | 1627 | 640 | 26.383 | 22.341 | 5962.238 | 605.228 | 6.8 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 29010 | 4822 | 1627 | 659 | 27.348 | 20.423 | 6251.467 | 574.877 | 7.0 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 29010 | 4805 | 1627 | 676 | 24.720 | 20.209 | 6379.719 | 595.477 | 7.2 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 28779 | 2569 | 1546 | 422 | 26.181 | 14.603 | 6617.453 | 526.833 | 7.3 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 28826 | 2622 | 1559 | 442 | 24.741 | 14.071 | 6526.121 | 523.278 | 7.3 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 28779 | 2553 | 1546 | 422 | 24.173 | 13.894 | 5493.361 | 510.535 | 6.2 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | no | 4 | 4 | 38328 | 7592 | 1770 | 972 | 32.537 | 32.362 | 10816.412 | 715.056 | 11.7 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 2 | no | 4 | 3 | 37199 | 7893 | 1249 | 1068 | 41.367 | 32.642 | 11494.999 | 728.378 | 12.4 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 3 | no | 4 | 3 | 37374 | 7948 | 1313 | 1091 | 34.260 | 30.423 | 12295.797 | 716.694 | 13.2 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 17695 | 1592 | 373 | 211 | 15.987 | 8.272 | 2647.736 | 326.269 | 3.1 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 2 | yes | 2 | 1 | 17695 | 2785 | 373 | 305 | 18.652 | 12.065 | 3186.032 | 332.758 | 3.7 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 3 | yes | 2 | 1 | 17695 | 1647 | 373 | 224 | 22.310 | 12.940 | 2561.658 | 355.857 | 3.1 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | no | 4 | 5 | 39229 | 10745 | 2020 | 1626 | 34.901 | 40.940 | 17037.216 | 871.336 | 18.1 s | not solved: cx primes.cx failed: error: primes.cx:4:10 struct 'string' not found in package 'main' error: primes.cx:6:6 syntax error: unexpected var |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 2 | no | 4 | 4 | 38641 | 8814 | 1746 | 1365 | 33.388 | 37.363 | 14651.981 | 816.592 | 15.7 s | not solved: cx primes.cx failed: error: primes.cx:4:11 struct 'string' not found in package 'main' error: primes.cx:18:12 str.concat was renamed to string.Concatenation in language version 2611200002, import "sys/string" error: primes.cx:18:29 str.concat was renamed to string.Concatenation in language version 2611200002, import "sys/string" |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 3 | yes | 4 | 3 | 37946 | 8805 | 1379 | 1353 | 33.553 | 38.769 | 15575.390 | 776.159 | 16.6 s |  |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | no | 4 | 4 | 39472 | 9796 | 2157 | 1483 | 33.832 | 44.454 | 14375.506 | 813.060 | 15.4 s | not solved: cx sort.cx failed: error: sort.cx:1:1 no package clause |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 2 | no | 3 | 3 | 28964 | 6588 | 1455 | 1160 | 25.813 | 34.333 | 15165.808 | 966.965 | 16.4 s | not solved: cx sort.cx failed: error: sort.cx:1:1 no package clause |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 3 | no | 4 | 4 | 39612 | 9010 | 2194 | 1492 | 45.225 | 42.528 | 14028.492 | 829.040 | 15.2 s | not solved: cx sort.cx failed: error: sort.cx:1:1 no package clause |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 3 | 4 | 28303 | 6139 | 1358 | 770 | 26.953 | 34.493 | 8716.991 | 561.057 | 9.5 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 2 | yes | 3 | 4 | 28292 | 6042 | 1330 | 726 | 25.592 | 25.618 | 8021.130 | 596.358 | 8.8 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 3 | yes | 3 | 4 | 28292 | 6023 | 1330 | 733 | 26.921 | 28.848 | 7578.586 | 555.527 | 8.3 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions |
|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 20 of 25 | 8 of 10 | 8 of 10 | 4 of 5 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 3 of 5 |

Each task ran 3 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 20 of 25 tasks; easy 8 of 10, medium 8 of 10, hard 4 of 5; write-program 2 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 3 of 5

Engines of the harnesses in the metrics below: `c-reference` is the C reference core, `cx-old-loop` is the CX port on the old loop of cx, and `cx-wasm` is the same port on the old loop inside cx.wasm under Node. The ports do not lower to the vm or to native, so no vm or cx-llvm time exists for them. These times were measured on 2026-11-29, when this report was written.

## Metrics per harness

This section shows what each harness measured on each task. It is written by `codingbench -mode report`, and every row of it, per round as well, is in [sonnet-5-5.metrics.tsv](sonnet-5-5.metrics.tsv). The charts are in [sonnet-5-5.chart.html](sonnet-5-5.chart.html).

- Encode, decode and network times are measured inside each harness, with clock_gettime in the C references and time.UnixNano in the CX ports. They differ from run to run, so nothing that replay compares holds them.
- Other time is the harness total minus encode, decode and network: tools, files and agent logic. Non-network time is encode, decode and other together. The total starts when the harness starts its agent, so it leaves out the start of cx; wall time in the TSV includes it.
- On cx-wasm the times have a resolution of 1 ms, since time.UnixNano on js/wasm reads the wall clock of Date. A short encode or decode there shows 0 or 1 ms per round.
- Network time of the C reference and of the recording is a real HTTP request through `backendstore post` to a server on the same host, with the start of that process. The CX ports replay their tapes, so their network time is the time to take the reply from the tape. No network is used there.
- A task is tagged network yes when it needs a network tool such as web_search. 0 of the 25 tasks are.

### Pass rate per model, agent and harness

| Model | Agent | Harness | Solved | Rate | easy | medium | hard |
|---|---|---|---|---|---|---|---|
| claude-sonnet-5-5 | femtoclaw | c-reference | 20 of 25 | 80% | 8 of 10 | 8 of 10 | 4 of 5 |
| claude-sonnet-5-5 | femtoclaw | cx-old-loop | 20 of 25 | 80% | 8 of 10 | 8 of 10 | 4 of 5 |
| claude-sonnet-5-5 | femtoclaw | cx-wasm | 20 of 25 | 80% | 8 of 10 | 8 of 10 | 4 of 5 |
| claude-sonnet-5-5 | femtoclaw | cx-old-loop (record) | 20 of 25 | 80% | 8 of 10 | 8 of 10 | 4 of 5 |

### Totals per agent, harness and network tag

| Agent | Harness | Network tag | Runs | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | c-reference | yes | 0 | | | | | | | | | |
| femtoclaw | c-reference | no | 75 | 250 | 113211 | 55302 | 27.863 | 7.333 | 1232.352 | 578.522 | 543.326 | 1810.874 |
| femtoclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop | no | 75 | 250 | 113211 | 55302 | 2133.995 | 1688.030 | 202.462 | 6225.835 | 2403.810 | 6428.297 |
| femtoclaw | cx-wasm | yes | 0 | | | | | | | | | |
| femtoclaw | cx-wasm | no | 75 | 250 | 113211 | 55302 | 19114.000 | 15791.000 | 1245.000 | 62836.000 | 27931.000 | 64081.000 |
| femtoclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop (record) | no | 75 | 250 | 113211 | 55302 | 2671.613 | 2099.920 | 608002.846 | 58692.408 | 53920.875 | 666695.254 |

### Per task, agent, run and harness

| Task | Network tag | Agent | Run | Harness | Solved | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | c-reference | yes | 4 | 1709 | 576 | 0.429 | 0.104 | 18.874 | 11.096 | 10.563 | 29.970 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1709 | 576 | 34.024 | 18.089 | 2.960 | 87.659 | 35.546 | 90.619 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1709 | 576 | 231.000 | 130.000 | 12.000 | 571.000 | 210.000 | 583.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1709 | 576 | 83.844 | 69.446 | 9768.235 | 1175.107 | 1021.817 | 10943.342 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | c-reference | yes | 4 | 1695 | 518 | 0.458 | 0.091 | 18.727 | 11.274 | 10.725 | 30.001 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 1695 | 518 | 38.880 | 17.987 | 3.901 | 83.562 | 26.695 | 87.463 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-wasm | yes | 4 | 1695 | 518 | 221.000 | 150.000 | 16.000 | 551.000 | 180.000 | 567.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 1695 | 518 | 50.281 | 37.664 | 8449.677 | 948.304 | 860.359 | 9397.981 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | c-reference | yes | 4 | 1688 | 537 | 0.404 | 0.100 | 20.142 | 9.900 | 9.396 | 30.042 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 1688 | 537 | 32.415 | 18.031 | 3.816 | 72.642 | 22.196 | 76.458 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-wasm | yes | 4 | 1688 | 537 | 205.000 | 120.000 | 13.000 | 530.000 | 205.000 | 543.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 1688 | 537 | 54.047 | 31.476 | 9219.102 | 857.613 | 772.090 | 10076.715 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | c-reference | yes | 3 | 679 | 238 | 0.312 | 0.082 | 16.799 | 5.534 | 5.140 | 22.333 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 679 | 238 | 31.371 | 11.875 | 2.013 | 59.586 | 16.340 | 61.599 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-wasm | yes | 3 | 679 | 238 | 168.000 | 87.000 | 8.000 | 399.000 | 144.000 | 407.000 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 679 | 238 | 27.813 | 15.230 | 3456.596 | 549.611 | 506.568 | 4006.207 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | c-reference | yes | 3 | 679 | 234 | 0.320 | 0.085 | 13.983 | 5.873 | 5.468 | 19.856 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 679 | 234 | 24.943 | 11.440 | 1.955 | 52.272 | 15.889 | 54.227 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-wasm | yes | 3 | 679 | 234 | 163.000 | 73.000 | 9.000 | 376.000 | 140.000 | 385.000 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 679 | 234 | 28.990 | 17.152 | 3188.417 | 576.256 | 530.114 | 3764.673 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | c-reference | yes | 3 | 679 | 234 | 0.311 | 0.083 | 13.831 | 6.152 | 5.758 | 19.983 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 679 | 234 | 23.853 | 11.031 | 1.445 | 49.785 | 14.901 | 51.230 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-wasm | yes | 3 | 679 | 234 | 152.000 | 74.000 | 8.000 | 362.000 | 136.000 | 370.000 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 679 | 234 | 27.825 | 15.258 | 3293.840 | 555.220 | 512.137 | 3849.060 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | c-reference | yes | 3 | 1020 | 461 | 0.304 | 0.082 | 14.698 | 4.723 | 4.337 | 19.421 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1020 | 461 | 23.701 | 16.000 | 2.389 | 69.545 | 29.844 | 71.934 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1020 | 461 | 156.000 | 100.000 | 9.000 | 462.000 | 206.000 | 471.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1020 | 461 | 28.557 | 24.628 | 4746.294 | 1167.922 | 1114.737 | 5914.216 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | c-reference | yes | 3 | 1020 | 449 | 0.313 | 0.086 | 14.634 | 5.531 | 5.132 | 20.165 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1020 | 449 | 24.832 | 18.439 | 2.175 | 74.512 | 31.241 | 76.687 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1020 | 449 | 158.000 | 96.000 | 10.000 | 499.000 | 245.000 | 509.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1020 | 449 | 83.063 | 33.755 | 5362.254 | 1260.251 | 1143.433 | 6622.505 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | c-reference | yes | 3 | 1020 | 432 | 0.353 | 0.089 | 15.165 | 6.372 | 5.930 | 21.537 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1020 | 432 | 23.959 | 15.623 | 2.424 | 71.766 | 32.184 | 74.190 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1020 | 432 | 163.000 | 97.000 | 12.000 | 1156.000 | 896.000 | 1168.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1020 | 432 | 54.981 | 40.917 | 5346.414 | 1192.102 | 1096.204 | 6538.516 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | c-reference | yes | 3 | 753 | 262 | 0.366 | 0.074 | 14.888 | 5.252 | 4.812 | 20.140 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 753 | 262 | 24.593 | 12.588 | 1.999 | 53.985 | 16.804 | 55.984 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-wasm | yes | 3 | 753 | 262 | 238.000 | 164.000 | 15.000 | 703.000 | 301.000 | 718.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 753 | 262 | 68.155 | 23.716 | 4200.303 | 1141.557 | 1049.686 | 5341.860 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | c-reference | yes | 3 | 753 | 299 | 0.336 | 0.086 | 14.617 | 6.404 | 5.982 | 21.021 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 753 | 299 | 23.956 | 11.657 | 1.700 | 54.912 | 19.299 | 56.612 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-wasm | yes | 3 | 753 | 299 | 442.000 | 201.000 | 32.000 | 980.000 | 337.000 | 1012.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 753 | 299 | 76.120 | 24.883 | 4016.782 | 882.346 | 781.343 | 4899.128 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | c-reference | yes | 3 | 753 | 299 | 0.330 | 0.068 | 14.441 | 5.357 | 4.959 | 19.798 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 753 | 299 | 26.633 | 15.044 | 2.426 | 61.951 | 20.274 | 64.377 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-wasm | yes | 3 | 753 | 299 | 195.000 | 108.000 | 12.000 | 537.000 | 234.000 | 549.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 753 | 299 | 40.935 | 25.784 | 3608.060 | 879.198 | 812.479 | 4487.258 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | c-reference | yes | 3 | 835 | 336 | 0.318 | 0.095 | 15.683 | 6.344 | 5.931 | 22.027 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 835 | 336 | 25.622 | 14.585 | 2.153 | 60.780 | 20.573 | 62.933 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-wasm | yes | 3 | 835 | 336 | 168.000 | 87.000 | 9.000 | 423.000 | 168.000 | 432.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 835 | 336 | 39.250 | 28.739 | 4304.496 | 695.453 | 627.464 | 4999.949 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | c-reference | yes | 3 | 834 | 353 | 0.290 | 0.072 | 14.296 | 4.952 | 4.590 | 19.248 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 834 | 353 | 24.087 | 11.891 | 2.183 | 55.237 | 19.259 | 57.420 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-wasm | yes | 3 | 834 | 353 | 162.000 | 114.000 | 9.000 | 458.000 | 182.000 | 467.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 834 | 353 | 40.099 | 24.685 | 4171.926 | 625.138 | 560.354 | 4797.064 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | c-reference | yes | 3 | 834 | 346 | 0.302 | 0.066 | 14.068 | 5.653 | 5.285 | 19.721 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 834 | 346 | 25.611 | 12.723 | 2.139 | 58.274 | 19.940 | 60.413 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-wasm | yes | 3 | 834 | 346 | 190.000 | 101.000 | 12.000 | 483.000 | 192.000 | 495.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 834 | 346 | 40.079 | 16.915 | 4112.464 | 550.306 | 493.312 | 4662.770 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | c-reference | yes | 3 | 1986 | 1070 | 0.454 | 0.106 | 18.356 | 6.879 | 6.319 | 25.235 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1986 | 1070 | 25.763 | 23.819 | 4.180 | 97.672 | 48.090 | 101.852 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1986 | 1070 | 178.000 | 164.000 | 17.000 | 689.000 | 347.000 | 706.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1986 | 1070 | 25.246 | 23.613 | 8847.136 | 794.208 | 745.349 | 9641.344 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | c-reference | yes | 3 | 2060 | 1124 | 0.314 | 0.081 | 15.344 | 6.227 | 5.832 | 21.571 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 2060 | 1124 | 24.645 | 25.076 | 3.092 | 99.072 | 49.351 | 102.164 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-wasm | yes | 3 | 2060 | 1124 | 149.000 | 139.000 | 13.000 | 639.000 | 351.000 | 652.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 2060 | 1124 | 34.041 | 35.360 | 9062.933 | 827.646 | 758.245 | 9890.579 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | c-reference | yes | 3 | 1986 | 1035 | 0.316 | 0.095 | 14.529 | 5.653 | 5.242 | 20.182 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1986 | 1035 | 23.638 | 22.585 | 4.482 | 89.643 | 43.420 | 94.125 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1986 | 1035 | 202.000 | 140.000 | 17.000 | 701.000 | 359.000 | 718.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1986 | 1035 | 37.086 | 44.541 | 8510.528 | 1434.197 | 1352.570 | 9944.725 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | c-reference | no | 5 | 1887 | 1853 | 0.493 | 0.162 | 22.928 | 12.963 | 12.308 | 35.891 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop | no | 5 | 1887 | 1853 | 43.895 | 58.039 | 4.220 | 152.230 | 50.296 | 156.450 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-wasm | no | 5 | 1887 | 1853 | 268.000 | 296.000 | 18.000 | 888.000 | 324.000 | 906.000 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop (record) | no | 5 | 1887 | 1853 | 62.533 | 68.456 | 18290.908 | 1307.033 | 1176.044 | 19597.941 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | c-reference | no | 4 | 1696 | 1328 | 0.494 | 0.124 | 19.941 | 9.559 | 8.941 | 29.500 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1696 | 1328 | 37.303 | 38.640 | 3.132 | 112.245 | 36.302 | 115.377 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-wasm | no | 4 | 1696 | 1328 | 225.000 | 218.000 | 11.000 | 770.000 | 327.000 | 781.000 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1696 | 1328 | 36.494 | 41.512 | 11812.942 | 900.341 | 822.335 | 12713.283 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | c-reference | no | 4 | 1626 | 1555 | 0.393 | 0.109 | 18.499 | 11.819 | 11.317 | 30.318 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-old-loop | no | 4 | 1626 | 1555 | 33.616 | 38.534 | 3.045 | 109.540 | 37.390 | 112.585 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-wasm | no | 4 | 1626 | 1555 | 592.000 | 514.000 | 21.000 | 2015.000 | 909.000 | 2036.000 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-old-loop (record) | no | 4 | 1626 | 1555 | 36.024 | 41.844 | 14541.991 | 931.552 | 853.684 | 15473.543 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | c-reference | yes | 3 | 835 | 336 | 0.303 | 0.091 | 15.181 | 5.336 | 4.942 | 20.517 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 835 | 336 | 22.777 | 17.553 | 1.606 | 60.553 | 20.223 | 62.159 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-wasm | yes | 3 | 835 | 336 | 176.000 | 108.000 | 10.000 | 462.000 | 178.000 | 472.000 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 835 | 336 | 26.169 | 21.611 | 5912.951 | 632.477 | 584.697 | 6545.428 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | c-reference | yes | 3 | 835 | 331 | 0.387 | 0.097 | 14.158 | 5.651 | 5.167 | 19.809 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 835 | 331 | 23.712 | 18.133 | 2.414 | 61.557 | 19.712 | 63.971 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-wasm | yes | 3 | 835 | 331 | 153.000 | 110.000 | 10.000 | 422.000 | 159.000 | 432.000 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 835 | 331 | 37.275 | 26.299 | 6248.077 | 600.123 | 536.549 | 6848.200 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | c-reference | yes | 3 | 835 | 335 | 0.291 | 0.084 | 14.341 | 5.255 | 4.880 | 19.596 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 835 | 335 | 23.119 | 17.115 | 2.129 | 60.177 | 19.943 | 62.306 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-wasm | yes | 3 | 835 | 335 | 166.000 | 121.000 | 11.000 | 448.000 | 161.000 | 459.000 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 835 | 335 | 33.526 | 18.444 | 5563.255 | 610.941 | 558.971 | 6174.196 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | c-reference | yes | 3 | 1836 | 817 | 0.409 | 0.121 | 16.291 | 10.315 | 9.785 | 26.606 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1836 | 817 | 25.044 | 22.462 | 2.523 | 84.135 | 36.629 | 86.658 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1836 | 817 | 203.000 | 194.000 | 13.000 | 737.000 | 340.000 | 750.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1836 | 817 | 25.889 | 25.818 | 7140.369 | 720.312 | 668.605 | 7860.681 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | c-reference | yes | 4 | 2286 | 679 | 0.448 | 0.103 | 20.714 | 5.943 | 5.392 | 26.657 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 2286 | 679 | 32.865 | 21.940 | 3.521 | 87.326 | 32.521 | 90.847 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-wasm | yes | 4 | 2286 | 679 | 226.000 | 190.000 | 11.000 | 739.000 | 323.000 | 750.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 2286 | 679 | 49.936 | 35.986 | 7002.100 | 882.290 | 796.368 | 7884.390 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | c-reference | yes | 4 | 2286 | 682 | 0.437 | 0.148 | 19.410 | 5.014 | 4.429 | 24.424 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 2286 | 682 | 36.225 | 22.192 | 3.407 | 92.604 | 34.187 | 96.011 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-wasm | yes | 4 | 2286 | 682 | 196.000 | 130.000 | 12.000 | 583.000 | 257.000 | 595.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 2286 | 682 | 38.045 | 21.982 | 6593.451 | 947.764 | 887.737 | 7541.215 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | c-reference | yes | 4 | 2051 | 1321 | 0.452 | 0.108 | 18.266 | 13.268 | 12.708 | 31.534 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 2051 | 1321 | 33.388 | 33.613 | 3.513 | 105.097 | 38.096 | 108.610 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-wasm | yes | 4 | 2051 | 1321 | 227.000 | 224.000 | 12.000 | 730.000 | 279.000 | 742.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 2051 | 1321 | 43.637 | 38.832 | 13746.506 | 1208.919 | 1126.450 | 14955.425 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | c-reference | yes | 4 | 1829 | 1116 | 0.387 | 0.102 | 18.849 | 9.550 | 9.061 | 28.399 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 1829 | 1116 | 33.510 | 29.570 | 3.275 | 100.966 | 37.886 | 104.241 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-wasm | yes | 4 | 1829 | 1116 | 196.000 | 164.000 | 11.000 | 843.000 | 483.000 | 854.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 1829 | 1116 | 41.275 | 29.643 | 12531.938 | 892.302 | 821.384 | 13424.240 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | c-reference | yes | 4 | 1837 | 1279 | 0.425 | 0.094 | 18.871 | 9.908 | 9.389 | 28.779 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 1837 | 1279 | 35.500 | 31.884 | 3.633 | 102.028 | 34.644 | 105.661 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-wasm | yes | 4 | 1837 | 1279 | 237.000 | 221.000 | 14.000 | 770.000 | 312.000 | 784.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 1837 | 1279 | 36.604 | 30.258 | 14835.219 | 824.648 | 757.786 | 15659.867 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | c-reference | yes | 4 | 1359 | 1275 | 0.396 | 0.153 | 20.139 | 8.911 | 8.362 | 29.050 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1359 | 1275 | 33.413 | 39.364 | 3.026 | 108.488 | 35.711 | 111.514 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1359 | 1275 | 225.000 | 238.000 | 14.000 | 744.000 | 281.000 | 758.000 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1359 | 1275 | 41.295 | 54.412 | 14840.198 | 1689.926 | 1594.219 | 16530.124 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | c-reference | no | 4 | 1836 | 1365 | 0.404 | 0.103 | 18.094 | 10.450 | 9.943 | 28.544 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1836 | 1365 | 35.822 | 44.233 | 3.316 | 123.797 | 43.742 | 127.113 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-wasm | no | 4 | 1836 | 1365 | 234.000 | 230.000 | 11.000 | 777.000 | 313.000 | 788.000 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1836 | 1365 | 59.089 | 52.733 | 17798.539 | 940.216 | 828.394 | 18738.755 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | c-reference | no | 4 | 1406 | 1159 | 0.416 | 0.123 | 19.787 | 9.520 | 8.981 | 29.307 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-old-loop | no | 4 | 1406 | 1159 | 33.911 | 32.121 | 1.759 | 106.208 | 40.176 | 107.967 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-wasm | no | 4 | 1406 | 1159 | 218.000 | 186.000 | 12.000 | 731.000 | 327.000 | 743.000 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-old-loop (record) | no | 4 | 1406 | 1159 | 37.055 | 42.893 | 13238.533 | 879.332 | 799.384 | 14117.865 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | c-reference | yes | 3 | 1081 | 368 | 0.355 | 0.096 | 13.591 | 5.517 | 5.066 | 19.108 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1081 | 368 | 23.824 | 15.798 | 2.118 | 58.111 | 18.489 | 60.229 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1081 | 368 | 194.000 | 127.000 | 12.000 | 550.000 | 229.000 | 562.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1081 | 368 | 32.453 | 21.604 | 5433.394 | 588.127 | 534.070 | 6021.521 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | c-reference | yes | 3 | 1059 | 356 | 0.343 | 0.080 | 14.290 | 4.930 | 4.507 | 19.220 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1059 | 356 | 23.905 | 12.512 | 2.023 | 55.063 | 18.646 | 57.086 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1059 | 356 | 159.000 | 106.000 | 14.000 | 482.000 | 217.000 | 496.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1059 | 356 | 27.794 | 14.750 | 5781.076 | 547.365 | 504.821 | 6328.441 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | c-reference | yes | 3 | 1081 | 393 | 0.358 | 0.085 | 16.138 | 5.052 | 4.609 | 21.190 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1081 | 393 | 23.509 | 19.562 | 2.269 | 62.050 | 18.979 | 64.319 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1081 | 393 | 157.000 | 110.000 | 10.000 | 432.000 | 165.000 | 442.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1081 | 393 | 26.431 | 17.355 | 5574.052 | 563.470 | 519.684 | 6137.522 |
| organize-files-copy-template | no | femtoclaw | 1 | c-reference | yes | 3 | 729 | 282 | 0.357 | 0.079 | 13.885 | 4.517 | 4.081 | 18.402 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 729 | 282 | 24.533 | 12.658 | 2.101 | 57.532 | 20.341 | 59.633 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-wasm | yes | 3 | 729 | 282 | 172.000 | 115.000 | 12.000 | 489.000 | 202.000 | 501.000 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 729 | 282 | 25.996 | 13.147 | 3261.845 | 571.949 | 532.806 | 3833.794 |
| organize-files-copy-template | no | femtoclaw | 2 | c-reference | yes | 3 | 729 | 299 | 0.306 | 0.067 | 13.211 | 5.504 | 5.131 | 18.715 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 729 | 299 | 24.063 | 12.084 | 1.600 | 56.789 | 20.642 | 58.389 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-wasm | yes | 3 | 729 | 299 | 169.000 | 83.000 | 12.000 | 441.000 | 189.000 | 453.000 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 729 | 299 | 26.363 | 16.125 | 3822.806 | 548.394 | 505.906 | 4371.200 |
| organize-files-copy-template | no | femtoclaw | 3 | c-reference | yes | 3 | 729 | 301 | 0.280 | 0.084 | 15.793 | 6.099 | 5.735 | 21.892 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 729 | 301 | 24.937 | 12.316 | 2.093 | 58.180 | 20.927 | 60.273 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-wasm | yes | 3 | 729 | 301 | 176.000 | 90.000 | 11.000 | 483.000 | 217.000 | 494.000 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 729 | 301 | 25.971 | 16.475 | 3921.907 | 562.612 | 520.166 | 4484.519 |
| organize-files-move-function | no | femtoclaw | 1 | c-reference | yes | 4 | 2148 | 705 | 0.514 | 0.098 | 20.439 | 9.479 | 8.867 | 29.918 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 2148 | 705 | 33.410 | 22.720 | 2.565 | 84.687 | 28.557 | 87.252 |
| organize-files-move-function | no | femtoclaw | 1 | cx-wasm | yes | 4 | 2148 | 705 | 798.000 | 493.000 | 31.000 | 2185.000 | 894.000 | 2216.000 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 2148 | 705 | 45.674 | 27.025 | 7048.482 | 849.011 | 776.312 | 7897.493 |
| organize-files-move-function | no | femtoclaw | 2 | c-reference | yes | 4 | 2148 | 738 | 0.451 | 0.103 | 19.573 | 9.391 | 8.837 | 28.964 |
| organize-files-move-function | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 2148 | 738 | 33.065 | 21.949 | 2.354 | 85.652 | 30.638 | 88.006 |
| organize-files-move-function | no | femtoclaw | 2 | cx-wasm | yes | 4 | 2148 | 738 | 662.000 | 482.000 | 63.000 | 1795.000 | 651.000 | 1858.000 |
| organize-files-move-function | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 2148 | 738 | 36.945 | 22.672 | 6791.270 | 786.194 | 726.577 | 7577.464 |
| organize-files-move-function | no | femtoclaw | 3 | c-reference | yes | 4 | 2148 | 789 | 0.484 | 0.111 | 19.463 | 12.289 | 11.694 | 31.752 |
| organize-files-move-function | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 2148 | 789 | 37.718 | 23.846 | 3.399 | 92.427 | 30.863 | 95.826 |
| organize-files-move-function | no | femtoclaw | 3 | cx-wasm | yes | 4 | 2148 | 789 | 278.000 | 258.000 | 18.000 | 867.000 | 331.000 | 885.000 |
| organize-files-move-function | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 2148 | 789 | 34.557 | 26.298 | 6943.978 | 809.192 | 748.337 | 7753.170 |
| organize-files-rename-global | no | femtoclaw | 1 | c-reference | yes | 3 | 1312 | 756 | 0.347 | 0.120 | 16.217 | 6.552 | 6.085 | 22.769 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1312 | 756 | 25.255 | 24.240 | 2.190 | 78.024 | 28.529 | 80.214 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1312 | 756 | 598.000 | 647.000 | 28.000 | 1999.000 | 754.000 | 2027.000 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1312 | 756 | 28.337 | 25.005 | 9120.389 | 612.003 | 558.661 | 9732.392 |
| organize-files-rename-global | no | femtoclaw | 2 | c-reference | yes | 3 | 1300 | 718 | 0.353 | 0.106 | 15.380 | 6.402 | 5.943 | 21.782 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1300 | 718 | 28.985 | 25.309 | 2.512 | 80.867 | 26.573 | 83.379 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1300 | 718 | 491.000 | 348.000 | 57.000 | 1538.000 | 699.000 | 1595.000 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1300 | 718 | 25.969 | 25.366 | 10878.912 | 619.051 | 567.716 | 11497.963 |
| organize-files-rename-global | no | femtoclaw | 3 | c-reference | yes | 3 | 1309 | 770 | 0.422 | 0.111 | 16.284 | 6.719 | 6.186 | 23.003 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1309 | 770 | 23.834 | 24.315 | 2.127 | 75.743 | 27.594 | 77.870 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1309 | 770 | 573.000 | 333.000 | 19.000 | 1811.000 | 905.000 | 1830.000 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1309 | 770 | 25.530 | 25.261 | 10801.492 | 614.118 | 563.327 | 11415.610 |
| organize-files-split-into-library | no | femtoclaw | 1 | c-reference | yes | 4 | 3841 | 1130 | 0.568 | 0.147 | 22.442 | 14.727 | 14.012 | 37.169 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 3841 | 1130 | 31.800 | 29.240 | 4.532 | 116.795 | 55.755 | 121.327 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-wasm | yes | 4 | 3841 | 1130 | 231.000 | 207.000 | 20.000 | 949.000 | 511.000 | 969.000 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 3841 | 1130 | 35.553 | 32.527 | 8915.404 | 998.398 | 930.318 | 9913.802 |
| organize-files-split-into-library | no | femtoclaw | 2 | c-reference | yes | 3 | 2363 | 1107 | 0.338 | 0.120 | 14.801 | 10.727 | 10.269 | 25.528 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 2363 | 1107 | 24.819 | 26.023 | 3.535 | 101.821 | 50.979 | 105.356 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-wasm | yes | 3 | 2363 | 1107 | 231.000 | 244.000 | 20.000 | 982.000 | 507.000 | 1002.000 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 2363 | 1107 | 27.081 | 26.863 | 8155.819 | 746.044 | 692.100 | 8901.863 |
| organize-files-split-into-library | no | femtoclaw | 3 | c-reference | yes | 4 | 3841 | 1157 | 0.435 | 0.122 | 18.596 | 13.591 | 13.034 | 32.187 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 3841 | 1157 | 33.521 | 33.115 | 4.925 | 125.616 | 58.980 | 130.541 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-wasm | yes | 4 | 3841 | 1157 | 289.000 | 273.000 | 27.000 | 1030.000 | 468.000 | 1057.000 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 3841 | 1157 | 32.661 | 34.537 | 9165.531 | 987.806 | 920.608 | 10153.337 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | c-reference | yes | 3 | 2732 | 777 | 0.382 | 0.097 | 14.380 | 5.593 | 5.114 | 19.973 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 2732 | 777 | 25.455 | 20.161 | 4.091 | 87.180 | 41.564 | 91.271 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-wasm | yes | 3 | 2732 | 777 | 181.000 | 146.000 | 19.000 | 653.000 | 326.000 | 672.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 2732 | 777 | 29.058 | 25.252 | 6783.378 | 672.026 | 617.716 | 7455.404 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | c-reference | yes | 3 | 2732 | 704 | 0.325 | 0.092 | 14.552 | 4.739 | 4.322 | 19.291 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 2732 | 704 | 26.434 | 19.329 | 3.597 | 87.797 | 42.034 | 91.394 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-wasm | yes | 3 | 2732 | 704 | 208.000 | 205.000 | 21.000 | 879.000 | 466.000 | 900.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 2732 | 704 | 29.085 | 18.636 | 6277.139 | 659.183 | 611.462 | 6936.322 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | c-reference | yes | 3 | 2864 | 744 | 0.306 | 0.068 | 14.233 | 4.694 | 4.320 | 18.927 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 2864 | 744 | 29.113 | 20.509 | 3.843 | 97.042 | 47.420 | 100.885 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-wasm | yes | 3 | 2864 | 744 | 180.000 | 127.000 | 11.000 | 662.000 | 355.000 | 673.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 2864 | 744 | 24.491 | 22.145 | 6663.662 | 694.210 | 647.574 | 7357.872 |
| run-and-debug-compile-error | no | femtoclaw | 1 | c-reference | yes | 3 | 1230 | 361 | 0.354 | 0.086 | 14.612 | 5.370 | 4.930 | 19.982 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1230 | 361 | 24.907 | 14.011 | 1.892 | 66.086 | 27.168 | 67.978 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1230 | 361 | 284.000 | 179.000 | 18.000 | 818.000 | 355.000 | 836.000 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1230 | 361 | 27.428 | 13.051 | 4356.844 | 590.693 | 550.214 | 4947.537 |
| run-and-debug-compile-error | no | femtoclaw | 2 | c-reference | yes | 3 | 1230 | 398 | 0.344 | 0.088 | 16.289 | 5.750 | 5.318 | 22.039 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1230 | 398 | 27.321 | 17.366 | 2.368 | 75.216 | 30.529 | 77.584 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1230 | 398 | 226.000 | 124.000 | 16.000 | 626.000 | 276.000 | 642.000 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1230 | 398 | 26.326 | 14.552 | 4586.063 | 571.393 | 530.515 | 5157.456 |
| run-and-debug-compile-error | no | femtoclaw | 3 | c-reference | yes | 3 | 1230 | 375 | 0.310 | 0.073 | 14.477 | 5.929 | 5.546 | 20.406 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1230 | 375 | 25.412 | 13.120 | 2.325 | 65.876 | 27.344 | 68.201 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1230 | 375 | 176.000 | 113.000 | 11.000 | 539.000 | 250.000 | 550.000 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1230 | 375 | 27.815 | 15.198 | 4572.876 | 556.796 | 513.783 | 5129.672 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | c-reference | yes | 3 | 1627 | 640 | 0.350 | 0.076 | 16.263 | 5.470 | 5.044 | 21.733 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1627 | 640 | 24.600 | 19.586 | 2.370 | 81.572 | 37.386 | 83.942 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1627 | 640 | 152.000 | 127.000 | 12.000 | 583.000 | 304.000 | 595.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1627 | 640 | 26.383 | 22.341 | 5962.238 | 653.952 | 605.228 | 6616.190 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | c-reference | yes | 3 | 1627 | 659 | 0.314 | 0.080 | 15.715 | 4.831 | 4.437 | 20.546 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1627 | 659 | 23.741 | 19.726 | 2.306 | 82.271 | 38.804 | 84.577 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1627 | 659 | 256.000 | 185.000 | 15.000 | 979.000 | 538.000 | 994.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1627 | 659 | 27.348 | 20.423 | 6251.467 | 622.648 | 574.877 | 6874.115 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | c-reference | yes | 3 | 1627 | 676 | 0.322 | 0.073 | 14.070 | 4.803 | 4.408 | 18.873 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1627 | 676 | 26.647 | 20.918 | 2.671 | 89.867 | 42.302 | 92.538 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1627 | 676 | 182.000 | 171.000 | 15.000 | 689.000 | 336.000 | 704.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1627 | 676 | 24.720 | 20.209 | 6379.719 | 640.406 | 595.477 | 7020.125 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | c-reference | yes | 3 | 1546 | 422 | 0.385 | 0.109 | 16.814 | 5.401 | 4.907 | 22.215 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1546 | 422 | 25.638 | 13.609 | 1.962 | 68.462 | 29.215 | 70.424 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1546 | 422 | 194.000 | 101.000 | 12.000 | 586.000 | 291.000 | 598.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1546 | 422 | 26.181 | 14.603 | 6617.453 | 567.617 | 526.833 | 7185.070 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | c-reference | yes | 3 | 1559 | 442 | 0.371 | 0.085 | 14.063 | 5.777 | 5.321 | 19.840 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1559 | 442 | 27.147 | 15.602 | 2.363 | 73.856 | 31.107 | 76.219 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1559 | 442 | 152.000 | 92.000 | 11.000 | 500.000 | 256.000 | 511.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1559 | 442 | 24.741 | 14.071 | 6526.121 | 562.090 | 523.278 | 7088.211 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | c-reference | yes | 3 | 1546 | 422 | 0.355 | 0.090 | 13.724 | 5.096 | 4.651 | 18.820 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1546 | 422 | 25.093 | 13.390 | 2.327 | 69.429 | 30.946 | 71.756 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1546 | 422 | 183.000 | 102.000 | 12.000 | 545.000 | 260.000 | 557.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1546 | 422 | 24.173 | 13.894 | 5493.361 | 548.602 | 510.535 | 6041.963 |
| write-program-fizzbuzz | no | femtoclaw | 1 | c-reference | no | 4 | 1770 | 972 | 0.449 | 0.133 | 22.483 | 13.531 | 12.949 | 36.014 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop | no | 4 | 1770 | 972 | 32.672 | 30.641 | 2.800 | 93.801 | 30.488 | 96.601 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-wasm | no | 4 | 1770 | 972 | 464.000 | 367.000 | 20.000 | 1346.000 | 515.000 | 1366.000 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop (record) | no | 4 | 1770 | 972 | 32.537 | 32.362 | 10816.412 | 779.955 | 715.056 | 11596.367 |
| write-program-fizzbuzz | no | femtoclaw | 2 | c-reference | no | 4 | 1249 | 1068 | 0.466 | 0.121 | 17.892 | 13.913 | 13.326 | 31.805 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1249 | 1068 | 33.564 | 31.764 | 1.846 | 101.097 | 35.769 | 102.943 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-wasm | no | 4 | 1249 | 1068 | 338.000 | 284.000 | 16.000 | 991.000 | 369.000 | 1007.000 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1249 | 1068 | 41.367 | 32.642 | 11494.999 | 802.387 | 728.378 | 12297.386 |
| write-program-fizzbuzz | no | femtoclaw | 3 | c-reference | no | 4 | 1313 | 1091 | 0.420 | 0.113 | 19.971 | 13.257 | 12.724 | 33.228 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-old-loop | no | 4 | 1313 | 1091 | 37.777 | 32.491 | 1.931 | 106.665 | 36.397 | 108.596 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-wasm | no | 4 | 1313 | 1091 | 248.000 | 234.000 | 12.000 | 894.000 | 412.000 | 906.000 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-old-loop (record) | no | 4 | 1313 | 1091 | 34.260 | 30.423 | 12295.797 | 781.377 | 716.694 | 13077.174 |
| write-program-hello | no | femtoclaw | 1 | c-reference | yes | 2 | 373 | 211 | 0.223 | 0.060 | 9.597 | 5.115 | 4.832 | 14.712 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 373 | 211 | 16.878 | 8.398 | 1.777 | 42.264 | 16.988 | 44.041 |
| write-program-hello | no | femtoclaw | 1 | cx-wasm | yes | 2 | 373 | 211 | 127.000 | 83.000 | 10.000 | 397.000 | 187.000 | 407.000 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 373 | 211 | 15.987 | 8.272 | 2647.736 | 350.528 | 326.269 | 2998.264 |
| write-program-hello | no | femtoclaw | 2 | c-reference | yes | 2 | 373 | 305 | 0.216 | 0.063 | 9.485 | 4.499 | 4.220 | 13.984 |
| write-program-hello | no | femtoclaw | 2 | cx-old-loop | yes | 2 | 373 | 305 | 16.666 | 11.381 | 1.924 | 45.944 | 17.897 | 47.868 |
| write-program-hello | no | femtoclaw | 2 | cx-wasm | yes | 2 | 373 | 305 | 109.000 | 79.000 | 8.000 | 375.000 | 187.000 | 383.000 |
| write-program-hello | no | femtoclaw | 2 | cx-old-loop (record) | yes | 2 | 373 | 305 | 18.652 | 12.065 | 3186.032 | 363.475 | 332.758 | 3549.507 |
| write-program-hello | no | femtoclaw | 3 | c-reference | yes | 2 | 373 | 224 | 0.196 | 0.061 | 9.574 | 5.619 | 5.362 | 15.193 |
| write-program-hello | no | femtoclaw | 3 | cx-old-loop | yes | 2 | 373 | 224 | 17.231 | 8.625 | 1.307 | 44.470 | 18.614 | 45.777 |
| write-program-hello | no | femtoclaw | 3 | cx-wasm | yes | 2 | 373 | 224 | 113.000 | 66.000 | 10.000 | 379.000 | 200.000 | 389.000 |
| write-program-hello | no | femtoclaw | 3 | cx-old-loop (record) | yes | 2 | 373 | 224 | 22.310 | 12.940 | 2561.658 | 391.107 | 355.857 | 2952.765 |
| write-program-primes-below-30 | no | femtoclaw | 1 | c-reference | no | 4 | 2020 | 1626 | 0.406 | 0.134 | 20.384 | 14.021 | 13.481 | 34.405 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop | no | 4 | 2020 | 1626 | 33.666 | 39.593 | 3.377 | 115.192 | 41.933 | 118.569 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-wasm | no | 4 | 2020 | 1626 | 296.000 | 492.000 | 19.000 | 1498.000 | 710.000 | 1517.000 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop (record) | no | 4 | 2020 | 1626 | 34.901 | 40.940 | 17037.216 | 947.177 | 871.336 | 17984.393 |
| write-program-primes-below-30 | no | femtoclaw | 2 | c-reference | no | 4 | 1746 | 1365 | 0.447 | 0.122 | 19.551 | 14.682 | 14.113 | 34.233 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1746 | 1365 | 33.337 | 33.555 | 3.346 | 110.137 | 43.245 | 113.483 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-wasm | no | 4 | 1746 | 1365 | 441.000 | 445.000 | 24.000 | 1623.000 | 737.000 | 1647.000 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1746 | 1365 | 33.388 | 37.363 | 14651.981 | 887.343 | 816.592 | 15539.324 |
| write-program-primes-below-30 | no | femtoclaw | 3 | c-reference | yes | 4 | 1379 | 1353 | 0.441 | 0.127 | 18.482 | 8.823 | 8.255 | 27.305 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 1379 | 1353 | 35.608 | 35.609 | 3.446 | 112.037 | 40.820 | 115.483 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-wasm | yes | 4 | 1379 | 1353 | 654.000 | 972.000 | 62.000 | 2510.000 | 884.000 | 2572.000 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 1379 | 1353 | 33.553 | 38.769 | 15575.390 | 848.481 | 776.159 | 16423.871 |
| write-program-sort-ints | no | femtoclaw | 1 | c-reference | no | 4 | 2157 | 1483 | 0.426 | 0.103 | 20.537 | 8.430 | 7.901 | 28.967 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop | no | 4 | 2157 | 1483 | 39.313 | 38.925 | 3.535 | 125.893 | 47.655 | 129.428 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-wasm | no | 4 | 2157 | 1483 | 477.000 | 687.000 | 33.000 | 2189.000 | 1025.000 | 2222.000 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop (record) | no | 4 | 2157 | 1483 | 33.832 | 44.454 | 14375.506 | 891.346 | 813.060 | 15266.852 |
| write-program-sort-ints | no | femtoclaw | 2 | c-reference | no | 3 | 1455 | 1160 | 0.341 | 0.073 | 14.105 | 12.602 | 12.188 | 26.707 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-old-loop | no | 3 | 1455 | 1160 | 24.823 | 27.660 | 2.451 | 99.646 | 47.163 | 102.097 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-wasm | no | 3 | 1455 | 1160 | 286.000 | 267.000 | 23.000 | 1056.000 | 503.000 | 1079.000 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-old-loop (record) | no | 3 | 1455 | 1160 | 25.813 | 34.333 | 15165.808 | 1027.111 | 966.965 | 16192.919 |
| write-program-sort-ints | no | femtoclaw | 3 | c-reference | no | 4 | 2194 | 1492 | 0.439 | 0.130 | 19.311 | 8.956 | 8.387 | 28.267 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-old-loop | no | 4 | 2194 | 1492 | 36.550 | 37.729 | 3.603 | 130.073 | 55.794 | 133.676 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-wasm | no | 4 | 2194 | 1492 | 358.000 | 374.000 | 18.000 | 1405.000 | 673.000 | 1423.000 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-old-loop (record) | no | 4 | 2194 | 1492 | 45.225 | 42.528 | 14028.492 | 916.793 | 829.040 | 14945.285 |
| write-program-square-function | no | femtoclaw | 1 | c-reference | yes | 3 | 1358 | 770 | 0.339 | 0.095 | 14.861 | 6.308 | 5.874 | 21.169 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1358 | 770 | 24.014 | 23.999 | 2.144 | 76.152 | 28.139 | 78.296 |
| write-program-square-function | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1358 | 770 | 202.000 | 230.000 | 15.000 | 684.000 | 252.000 | 699.000 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1358 | 770 | 26.953 | 34.493 | 8716.991 | 622.503 | 561.057 | 9339.494 |
| write-program-square-function | no | femtoclaw | 2 | c-reference | yes | 3 | 1330 | 726 | 0.349 | 0.097 | 13.585 | 5.648 | 5.202 | 19.233 |
| write-program-square-function | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1330 | 726 | 32.439 | 26.837 | 2.197 | 91.882 | 32.606 | 94.079 |
| write-program-square-function | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1330 | 726 | 157.000 | 170.000 | 13.000 | 604.000 | 277.000 | 617.000 |
| write-program-square-function | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1330 | 726 | 25.592 | 25.618 | 8021.130 | 647.568 | 596.358 | 8668.698 |
| write-program-square-function | no | femtoclaw | 3 | c-reference | yes | 3 | 1330 | 733 | 0.311 | 0.088 | 14.695 | 5.531 | 5.132 | 20.226 |
| write-program-square-function | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1330 | 733 | 24.145 | 23.933 | 2.369 | 76.765 | 28.687 | 79.134 |
| write-program-square-function | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1330 | 733 | 209.000 | 164.000 | 11.000 | 615.000 | 242.000 | 626.000 |
| write-program-square-function | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1330 | 733 | 26.921 | 28.848 | 7578.586 | 611.296 | 555.527 | 8189.882 |
