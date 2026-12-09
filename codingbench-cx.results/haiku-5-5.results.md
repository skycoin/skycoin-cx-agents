# Coding benchmark run

Model: anthropic at https://api.anthropic.com/v1/messages, model claude-haiku-5-5
Recorded: 2026-11-29 19:07 UTC
Runs per task: 3, a task counts as solved when 2 of them solve it
Cost: $0.1074 from the usage of the replies

| Task | Tier | Category | Network tag | Agent | Run | Solved | Model turns | Tool calls | Bytes sent | Bytes received | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Other ms | Wall time | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 1 | yes | 4 | 6 | 38205 | 6455 | 1892 | 981 | 33.734 | 29.496 | 5984.349 | 755.987 | 7.0 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 2 | yes | 4 | 5 | 37927 | 6004 | 1756 | 804 | 36.508 | 29.133 | 5585.032 | 693.780 | 6.5 s |  |
| fix-bug-compile-error-in-three-files | medium | fix-bug | no | femtoclaw | 3 | yes | 4 | 5 | 37890 | 6156 | 1733 | 904 | 33.824 | 28.710 | 5702.556 | 720.402 | 6.7 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 26944 | 2070 | 683 | 231 | 27.750 | 13.019 | 2765.780 | 456.947 | 3.5 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 26944 | 2074 | 683 | 236 | 26.196 | 12.877 | 2703.905 | 456.133 | 3.4 s |  |
| fix-bug-greeting-typo | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 26944 | 2088 | 683 | 243 | 26.582 | 12.882 | 2514.513 | 567.305 | 3.3 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 28163 | 5963 | 1153 | 839 | 24.224 | 24.637 | 5371.449 | 594.835 | 6.2 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27737 | 7567 | 1020 | 1012 | 25.474 | 31.867 | 6921.175 | 605.431 | 7.8 s |  |
| fix-bug-max-of-negatives | medium | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27895 | 4666 | 1065 | 514 | 24.288 | 21.551 | 4082.785 | 557.569 | 4.9 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27132 | 2037 | 753 | 218 | 29.217 | 12.160 | 2698.875 | 470.032 | 3.4 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27132 | 3039 | 753 | 258 | 28.720 | 16.604 | 2684.865 | 468.188 | 3.4 s |  |
| fix-bug-remove-debug-print | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27132 | 2053 | 753 | 226 | 30.313 | 14.128 | 2689.972 | 479.091 | 3.4 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 1 | yes | 3 | 2 | 27242 | 3226 | 826 | 357 | 31.172 | 18.924 | 3102.819 | 504.875 | 3.9 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 2 | yes | 3 | 2 | 27260 | 3233 | 839 | 363 | 26.936 | 18.695 | 3421.246 | 1461.876 | 5.1 s |  |
| fix-bug-sum-off-by-one | easy | fix-bug | no | femtoclaw | 3 | yes | 3 | 2 | 27242 | 3239 | 826 | 349 | 43.748 | 19.868 | 3711.620 | 907.235 | 5.3 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 1 | yes | 3 | 4 | 30949 | 10012 | 2380 | 2024 | 41.620 | 44.143 | 9986.079 | 776.188 | 11.4 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 2 | yes | 3 | 4 | 30499 | 9379 | 2232 | 1813 | 25.432 | 38.056 | 8471.000 | 683.778 | 9.4 s |  |
| fix-bug-three-bugs-two-files | hard | fix-bug | no | femtoclaw | 3 | yes | 3 | 4 | 30414 | 9701 | 2191 | 1914 | 26.797 | 44.073 | 9162.573 | 762.081 | 10.2 s |  |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 1 | no | 3 | 2 | 27458 | 7029 | 789 | 817 | 26.264 | 25.174 | 5715.020 | 561.816 | 6.5 s | not solved: table.cx is missing |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 2 | no | 4 | 3 | 37366 | 9625 | 1296 | 1265 | 34.021 | 38.114 | 8066.193 | 791.794 | 9.1 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-aligned-table | medium | follow-instructions | no | femtoclaw | 3 | no | 5 | 5 | 47841 | 11272 | 2002 | 1344 | 43.533 | 58.517 | 9376.838 | 2102.829 | 11.8 s | not solved: cx table.cx failed: error: table.cx:1:1 no package clause |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 1 | yes | 3 | 2 | 27427 | 3187 | 837 | 303 | 26.028 | 18.597 | 2897.963 | 1159.801 | 4.3 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 2 | yes | 3 | 2 | 27427 | 3066 | 837 | 269 | 40.884 | 23.191 | 3752.876 | 607.857 | 4.7 s |  |
| follow-instructions-change-version-only | easy | follow-instructions | no | femtoclaw | 3 | yes | 3 | 2 | 27427 | 3208 | 837 | 307 | 34.715 | 20.453 | 3238.462 | 991.881 | 4.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 1 | yes | 3 | 3 | 28523 | 6817 | 1402 | 978 | 28.229 | 40.733 | 5663.244 | 643.823 | 6.7 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 2 | yes | 3 | 3 | 28487 | 6887 | 1392 | 942 | 25.727 | 25.629 | 5640.111 | 591.329 | 6.5 s |  |
| follow-instructions-clamp-signature | medium | follow-instructions | no | femtoclaw | 3 | yes | 3 | 3 | 28487 | 6737 | 1392 | 941 | 25.735 | 26.540 | 5518.327 | 608.857 | 6.3 s |  |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 1 | no | 4 | 4 | 38736 | 9328 | 1869 | 1563 | 34.554 | 36.092 | 10124.695 | 773.796 | 11.2 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 2 | no | 6 | 7 | 60829 | 14783 | 3561 | 2371 | 51.255 | 59.572 | 16343.372 | 1160.219 | 17.8 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-report-from-spec | hard | follow-instructions | no | femtoclaw | 3 | no | 6 | 7 | 61972 | 13599 | 4081 | 1975 | 52.312 | 53.830 | 15275.129 | 1187.871 | 16.8 s | not solved: cx report/main.cx report/data.cx failed: error: report/main.cx:1:1 no package clause error: report/data.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 1 | no | 5 | 4 | 47744 | 10460 | 2028 | 1438 | 42.185 | 43.325 | 9008.857 | 970.974 | 10.2 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 2 | no | 4 | 3 | 37153 | 9527 | 1231 | 1209 | 53.643 | 39.509 | 7855.079 | 826.149 | 8.9 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| follow-instructions-squares-csv | easy | follow-instructions | no | femtoclaw | 3 | no | 3 | 3 | 28209 | 6566 | 1135 | 1029 | 33.970 | 27.763 | 5854.657 | 581.625 | 6.7 s | not solved: cx squares.cx failed: error: squares.cx:1:1 no package clause |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 27674 | 6101 | 1059 | 651 | 28.706 | 39.078 | 6125.801 | 1020.568 | 7.4 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 2 | yes | 3 | 3 | 27674 | 5967 | 1059 | 613 | 29.075 | 24.708 | 5365.819 | 563.066 | 6.2 s |  |
| organize-files-change-setting-in-config | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 27674 | 5976 | 1059 | 609 | 26.810 | 25.365 | 4972.472 | 539.720 | 5.7 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 1 | yes | 4 | 5 | 37916 | 4457 | 1764 | 565 | 36.399 | 26.277 | 4476.731 | 670.127 | 5.4 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 2 | yes | 4 | 4 | 37705 | 4577 | 1643 | 572 | 37.239 | 24.887 | 4314.998 | 651.946 | 5.2 s |  |
| organize-files-copy-template | easy | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 27454 | 3646 | 944 | 453 | 29.579 | 17.163 | 3298.810 | 562.660 | 4.1 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 3 | 27796 | 4224 | 1023 | 635 | 26.692 | 18.760 | 4056.449 | 535.339 | 4.8 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 3 | 27796 | 5104 | 1023 | 640 | 27.997 | 22.503 | 4458.709 | 554.502 | 5.2 s |  |
| organize-files-move-function | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 3 | 27833 | 6457 | 1059 | 782 | 28.014 | 26.470 | 4878.812 | 569.588 | 5.7 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 1 | yes | 3 | 4 | 28121 | 6685 | 1242 | 855 | 29.844 | 29.384 | 5231.745 | 565.676 | 6.0 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 2 | yes | 3 | 4 | 28121 | 6735 | 1242 | 872 | 34.851 | 40.287 | 5589.182 | 697.906 | 6.5 s |  |
| organize-files-rename-global | medium | organize-files | no | femtoclaw | 3 | yes | 3 | 4 | 28246 | 6684 | 1280 | 864 | 43.648 | 26.491 | 5334.256 | 571.667 | 6.2 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 1 | yes | 4 | 7 | 42776 | 9651 | 3833 | 1473 | 46.244 | 40.538 | 7727.495 | 905.353 | 9.1 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 2 | yes | 3 | 6 | 30823 | 7821 | 2363 | 1339 | 26.392 | 36.941 | 6431.920 | 661.130 | 7.3 s |  |
| organize-files-split-into-library | hard | organize-files | no | femtoclaw | 3 | yes | 3 | 6 | 30823 | 7672 | 2363 | 1255 | 25.123 | 33.182 | 6061.169 | 681.807 | 7.0 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 1 | yes | 4 | 6 | 44407 | 10928 | 4849 | 1765 | 43.981 | 48.266 | 11299.843 | 1032.906 | 12.6 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 2 | yes | 3 | 5 | 32272 | 8884 | 3122 | 1621 | 26.304 | 46.422 | 9596.850 | 715.620 | 10.6 s |  |
| run-and-debug-calendar-tests | hard | run-and-debug | no | femtoclaw | 3 | yes | 4 | 6 | 44447 | 10757 | 4868 | 1706 | 37.344 | 45.678 | 10845.130 | 971.121 | 12.1 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 1 | yes | 3 | 4 | 28923 | 5280 | 1506 | 695 | 24.986 | 27.546 | 5315.590 | 613.247 | 6.2 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 28485 | 5061 | 1309 | 620 | 26.306 | 21.979 | 5999.272 | 579.636 | 6.8 s |  |
| run-and-debug-compile-error | easy | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 28524 | 5370 | 1320 | 696 | 27.728 | 22.244 | 5214.587 | 600.573 | 6.0 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 29233 | 6302 | 1727 | 868 | 26.820 | 33.659 | 8012.626 | 663.908 | 8.9 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 29221 | 6378 | 1719 | 902 | 27.913 | 25.995 | 6497.820 | 721.878 | 7.4 s |  |
| run-and-debug-failing-self-test | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 29172 | 6372 | 1692 | 894 | 38.409 | 26.450 | 6869.545 | 646.677 | 7.8 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 1 | yes | 3 | 3 | 28908 | 4775 | 1592 | 602 | 24.759 | 21.989 | 6795.575 | 593.345 | 7.6 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 2 | yes | 3 | 3 | 28908 | 4586 | 1595 | 521 | 26.097 | 21.362 | 5314.838 | 563.678 | 6.1 s |  |
| run-and-debug-index-out-of-range | medium | run-and-debug | no | femtoclaw | 3 | yes | 3 | 3 | 28942 | 3759 | 1602 | 525 | 25.024 | 17.889 | 5129.346 | 581.228 | 5.9 s |  |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 1 | no | 2 | 1 | 18054 | 3430 | 563 | 545 | 24.185 | 14.847 | 4372.986 | 367.328 | 5.0 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 2 | no | 2 | 1 | 18054 | 3448 | 563 | 545 | 16.701 | 13.881 | 3805.140 | 371.343 | 4.4 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-fizzbuzz | easy | write-program | no | femtoclaw | 3 | no | 2 | 2 | 18621 | 3688 | 826 | 668 | 16.868 | 15.805 | 4347.467 | 410.526 | 5.0 s | not solved: cx fizzbuzz.cx failed: error: fizzbuzz.cx:1:1 no package clause |
| write-program-hello | easy | write-program | no | femtoclaw | 1 | yes | 2 | 1 | 17693 | 2951 | 373 | 348 | 17.603 | 19.927 | 3033.051 | 347.777 | 3.6 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 2 | yes | 3 | 2 | 26886 | 4845 | 627 | 515 | 29.973 | 20.873 | 5723.553 | 533.179 | 6.5 s |  |
| write-program-hello | easy | write-program | no | femtoclaw | 3 | yes | 3 | 2 | 26886 | 5008 | 627 | 552 | 25.393 | 20.641 | 4699.331 | 516.153 | 5.4 s |  |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 1 | no | 5 | 4 | 47322 | 12245 | 1669 | 1591 | 45.319 | 47.440 | 9454.014 | 972.034 | 10.7 s | not solved: cx primes.cx failed: error: primes.cx:1:1 no package clause |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 2 | no | 3 | 3 | 27634 | 6885 | 881 | 796 | 25.104 | 31.341 | 5674.052 | 607.839 | 6.5 s | not solved: primes.cx is missing |
| write-program-primes-below-30 | medium | write-program | no | femtoclaw | 3 | no | 3 | 2 | 27216 | 7038 | 656 | 821 | 36.145 | 30.827 | 5970.846 | 924.684 | 7.2 s | not solved: primes.cx is missing |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 1 | no | 3 | 2 | 28309 | 7822 | 1198 | 1603 | 98.826 | 86.052 | 9945.619 | 1365.689 | 12.5 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:21 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 2 | no | 2 | 2 | 20167 | 8065 | 1463 | 1861 | 26.218 | 36.775 | 9312.441 | 616.551 | 10.3 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:9:21 syntax error: unexpected comma, expected { |
| write-program-sort-ints | hard | write-program | no | femtoclaw | 3 | no | 2 | 2 | 20193 | 5817 | 1475 | 1435 | 22.099 | 38.592 | 6977.064 | 562.828 | 7.8 s | not solved: cx sort.cx failed: error: sort.cx:3:8 could not import fmt ($CXPATH/src/fmt: source file or library not found) error: sort.cx:8:21 syntax error: unexpected comma, expected { |
| write-program-square-function | medium | write-program | no | femtoclaw | 1 | yes | 3 | 4 | 28153 | 6729 | 1270 | 910 | 33.501 | 27.613 | 5307.273 | 667.549 | 6.2 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 2 | yes | 3 | 4 | 28174 | 6652 | 1308 | 893 | 35.640 | 33.602 | 5368.832 | 600.175 | 6.3 s |  |
| write-program-square-function | medium | write-program | no | femtoclaw | 3 | yes | 3 | 4 | 28243 | 6483 | 1364 | 889 | 37.107 | 47.257 | 5234.905 | 734.981 | 6.2 s |  |

| Agent | all | easy | medium | hard | write-program | fix-bug | run-and-debug | organize-files | follow-instructions |
|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | 19 of 25 | 8 of 10 | 8 of 10 | 3 of 5 | 2 of 5 | 6 of 6 | 4 of 4 | 5 of 5 | 2 of 5 |

Each task ran 3 times per agent and counts as solved when 2 of the runs solved it.
zclaw is not run: it has no file tools.

summary femtoclaw: solved 19 of 25 tasks; easy 8 of 10, medium 8 of 10, hard 3 of 5; write-program 2 of 5, fix-bug 6 of 6, run-and-debug 4 of 4, organize-files 5 of 5, follow-instructions 2 of 5

Engines of the harnesses in the metrics below: `c-reference` is the C reference core, `cx-old-loop` is the CX port on the old loop of cx, and `cx-wasm` is the same port on the old loop inside cx.wasm under Node. The ports do not lower to the vm or to native, so no vm or cx-llvm time exists for them. These times were measured on 2026-11-29, when this report was written.

## Metrics per harness

This section shows what each harness measured on each task. It is written by `codingbench -mode report`, and every row of it, per round as well, is in [haiku-5-5.metrics.tsv](haiku-5-5.metrics.tsv). The charts are in [haiku-5-5.chart.html](haiku-5-5.chart.html).

- Encode, decode and network times are measured inside each harness, with clock_gettime in the C references and time.UnixNano in the CX ports. They differ from run to run, so nothing that replay compares holds them.
- Other time is the harness total minus encode, decode and network: tools, files and agent logic. Non-network time is encode, decode and other together. The total starts when the harness starts its agent, so it leaves out the start of cx; wall time in the TSV includes it.
- On cx-wasm the times have a resolution of 1 ms, since time.UnixNano on js/wasm reads the wall clock of Date. A short encode or decode there shows 0 or 1 ms per round.
- Network time of the C reference and of the recording is a real HTTP request through `backendstore post` to a server on the same host, with the start of that process. The CX ports replay their tapes, so their network time is the time to take the reply from the tape. No network is used there.
- A task is tagged network yes when it needs a network tool such as web_search. 0 of the 25 tasks are.

### Pass rate per model, agent and harness

| Model | Agent | Harness | Solved | Rate | easy | medium | hard |
|---|---|---|---|---|---|---|---|
| claude-haiku-5-5 | femtoclaw | c-reference | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | femtoclaw | cx-old-loop | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | femtoclaw | cx-wasm | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |
| claude-haiku-5-5 | femtoclaw | cx-old-loop (record) | 19 of 25 | 76% | 8 of 10 | 8 of 10 | 3 of 5 |

### Totals per agent, harness and network tag

| Agent | Harness | Network tag | Runs | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| femtoclaw | c-reference | yes | 0 | | | | | | | | | |
| femtoclaw | c-reference | no | 75 | 242 | 111630 | 67602 | 27.373 | 7.744 | 1236.308 | 540.206 | 505.089 | 1776.514 |
| femtoclaw | cx-old-loop | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop | no | 75 | 242 | 111630 | 67602 | 2080.843 | 1980.226 | 198.099 | 6449.684 | 2388.615 | 6647.783 |
| femtoclaw | cx-wasm | yes | 0 | | | | | | | | | |
| femtoclaw | cx-wasm | no | 75 | 242 | 111630 | 67602 | 17704.000 | 16553.000 | 1315.000 | 59668.000 | 25411.000 | 60983.000 |
| femtoclaw | cx-old-loop (record) | yes | 0 | | | | | | | | | |
| femtoclaw | cx-old-loop (record) | no | 75 | 242 | 111630 | 67602 | 2418.556 | 2244.848 | 456333.380 | 57779.266 | 53115.862 | 514112.646 |

### Per task, agent, run and harness

| Task | Network tag | Agent | Run | Harness | Solved | Rounds | Tokens in | Tokens out | Encode ms | Decode ms | Network ms | Non-network ms | Other ms | Total ms |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | c-reference | yes | 4 | 1892 | 981 | 0.450 | 0.133 | 20.304 | 9.768 | 9.185 | 30.072 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1892 | 981 | 39.571 | 32.759 | 2.429 | 99.000 | 26.670 | 101.429 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1892 | 981 | 257.000 | 217.000 | 16.000 | 726.000 | 252.000 | 742.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1892 | 981 | 33.734 | 29.496 | 5984.349 | 819.217 | 755.987 | 6803.566 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | c-reference | yes | 4 | 1756 | 804 | 0.415 | 0.098 | 18.428 | 9.507 | 8.994 | 27.935 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 1756 | 804 | 33.877 | 25.076 | 3.021 | 82.173 | 23.220 | 85.194 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-wasm | yes | 4 | 1756 | 804 | 302.000 | 233.000 | 16.000 | 788.000 | 253.000 | 804.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 1756 | 804 | 36.508 | 29.133 | 5585.032 | 759.421 | 693.780 | 6344.453 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | c-reference | yes | 4 | 1733 | 904 | 0.387 | 0.103 | 18.844 | 10.044 | 9.554 | 28.888 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 1733 | 904 | 37.022 | 28.051 | 3.172 | 94.732 | 29.659 | 97.904 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-wasm | yes | 4 | 1733 | 904 | 313.000 | 265.000 | 18.000 | 903.000 | 325.000 | 921.000 |
| fix-bug-compile-error-in-three-files | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 1733 | 904 | 33.824 | 28.710 | 5702.556 | 782.936 | 720.402 | 6485.492 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | c-reference | yes | 3 | 683 | 231 | 0.470 | 0.105 | 16.220 | 8.892 | 8.317 | 25.112 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 683 | 231 | 24.808 | 11.616 | 2.083 | 53.338 | 16.914 | 55.421 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-wasm | yes | 3 | 683 | 231 | 235.000 | 142.000 | 18.000 | 573.000 | 196.000 | 591.000 |
| fix-bug-greeting-typo | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 683 | 231 | 27.750 | 13.019 | 2765.780 | 497.716 | 456.947 | 3263.496 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | c-reference | yes | 3 | 683 | 236 | 0.310 | 0.083 | 15.129 | 5.892 | 5.499 | 21.021 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 683 | 236 | 24.821 | 11.227 | 2.181 | 51.076 | 15.028 | 53.257 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-wasm | yes | 3 | 683 | 236 | 256.000 | 143.000 | 16.000 | 605.000 | 206.000 | 621.000 |
| fix-bug-greeting-typo | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 683 | 236 | 26.196 | 12.877 | 2703.905 | 495.206 | 456.133 | 3199.111 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | c-reference | yes | 3 | 683 | 243 | 0.321 | 0.077 | 15.459 | 5.348 | 4.950 | 20.807 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 683 | 243 | 26.235 | 14.682 | 2.349 | 56.983 | 16.066 | 59.332 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-wasm | yes | 3 | 683 | 243 | 198.000 | 107.000 | 15.000 | 520.000 | 215.000 | 535.000 |
| fix-bug-greeting-typo | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 683 | 243 | 26.582 | 12.882 | 2514.513 | 606.769 | 567.305 | 3121.282 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | c-reference | yes | 3 | 1153 | 839 | 0.335 | 0.090 | 13.859 | 6.394 | 5.969 | 20.253 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1153 | 839 | 24.331 | 22.454 | 2.501 | 78.427 | 31.642 | 80.928 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1153 | 839 | 252.000 | 222.000 | 27.000 | 778.000 | 304.000 | 805.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1153 | 839 | 24.224 | 24.637 | 5371.449 | 643.696 | 594.835 | 6015.145 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | c-reference | yes | 3 | 1020 | 1012 | 0.349 | 0.104 | 14.895 | 5.876 | 5.423 | 20.771 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1020 | 1012 | 24.600 | 26.863 | 2.298 | 83.627 | 32.164 | 85.925 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1020 | 1012 | 201.000 | 200.000 | 15.000 | 730.000 | 329.000 | 745.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1020 | 1012 | 25.474 | 31.867 | 6921.175 | 662.772 | 605.431 | 7583.947 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | c-reference | yes | 3 | 1065 | 514 | 0.303 | 0.089 | 14.253 | 6.844 | 6.452 | 21.097 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1065 | 514 | 31.727 | 19.808 | 2.430 | 80.286 | 28.751 | 82.716 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1065 | 514 | 198.000 | 191.000 | 17.000 | 641.000 | 252.000 | 658.000 |
| fix-bug-max-of-negatives | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1065 | 514 | 24.288 | 21.551 | 4082.785 | 603.408 | 557.569 | 4686.193 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | c-reference | yes | 3 | 753 | 218 | 0.336 | 0.103 | 15.608 | 5.163 | 4.724 | 20.771 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 753 | 218 | 24.312 | 11.686 | 1.830 | 51.364 | 15.366 | 53.194 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-wasm | yes | 3 | 753 | 218 | 244.000 | 102.000 | 14.000 | 555.000 | 209.000 | 569.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 753 | 218 | 29.217 | 12.160 | 2698.875 | 511.409 | 470.032 | 3210.284 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | c-reference | yes | 3 | 753 | 258 | 0.309 | 0.078 | 14.290 | 4.805 | 4.418 | 19.095 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 753 | 258 | 25.169 | 14.486 | 2.266 | 56.491 | 16.836 | 58.757 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-wasm | yes | 3 | 753 | 258 | 180.000 | 125.000 | 12.000 | 529.000 | 224.000 | 541.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 753 | 258 | 28.720 | 16.604 | 2684.865 | 513.512 | 468.188 | 3198.377 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | c-reference | yes | 3 | 753 | 226 | 0.366 | 0.073 | 14.345 | 6.304 | 5.865 | 20.649 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 753 | 226 | 28.502 | 12.579 | 2.245 | 57.956 | 16.875 | 60.201 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-wasm | yes | 3 | 753 | 226 | 221.000 | 89.000 | 13.000 | 519.000 | 209.000 | 532.000 |
| fix-bug-remove-debug-print | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 753 | 226 | 30.313 | 14.128 | 2689.972 | 523.532 | 479.091 | 3213.504 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | c-reference | yes | 3 | 826 | 357 | 0.319 | 0.087 | 15.270 | 5.631 | 5.225 | 20.901 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 826 | 357 | 24.944 | 15.713 | 2.030 | 59.586 | 18.929 | 61.616 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-wasm | yes | 3 | 826 | 357 | 195.000 | 148.000 | 13.000 | 555.000 | 212.000 | 568.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 826 | 357 | 31.172 | 18.924 | 3102.819 | 554.971 | 504.875 | 3657.790 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | c-reference | yes | 3 | 839 | 363 | 0.385 | 0.109 | 16.911 | 5.176 | 4.682 | 22.087 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 839 | 363 | 25.646 | 17.731 | 2.005 | 62.446 | 19.069 | 64.451 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-wasm | yes | 3 | 839 | 363 | 204.000 | 124.000 | 14.000 | 539.000 | 211.000 | 553.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 839 | 363 | 26.936 | 18.695 | 3421.246 | 1507.507 | 1461.876 | 4928.753 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | c-reference | yes | 3 | 826 | 349 | 0.305 | 0.075 | 14.850 | 5.981 | 5.601 | 20.831 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 826 | 349 | 23.389 | 15.645 | 1.666 | 57.226 | 18.192 | 58.892 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-wasm | yes | 3 | 826 | 349 | 252.000 | 188.000 | 17.000 | 686.000 | 246.000 | 703.000 |
| fix-bug-sum-off-by-one | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 826 | 349 | 43.748 | 19.868 | 3711.620 | 970.851 | 907.235 | 4682.471 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | c-reference | yes | 3 | 2380 | 2024 | 0.302 | 0.092 | 14.833 | 6.232 | 5.838 | 21.065 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 2380 | 2024 | 26.881 | 37.136 | 3.791 | 112.753 | 48.736 | 116.544 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-wasm | yes | 3 | 2380 | 2024 | 183.000 | 264.000 | 19.000 | 896.000 | 449.000 | 915.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 2380 | 2024 | 41.620 | 44.143 | 9986.079 | 861.951 | 776.188 | 10848.030 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | c-reference | yes | 3 | 2232 | 1813 | 0.360 | 0.127 | 15.037 | 5.821 | 5.334 | 20.858 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 2232 | 1813 | 27.896 | 37.979 | 2.744 | 111.700 | 45.825 | 114.444 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-wasm | yes | 3 | 2232 | 1813 | 190.000 | 263.000 | 22.000 | 926.000 | 473.000 | 948.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 2232 | 1813 | 25.432 | 38.056 | 8471.000 | 747.266 | 683.778 | 9218.266 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | c-reference | yes | 3 | 2191 | 1914 | 0.313 | 0.098 | 14.627 | 6.042 | 5.631 | 20.669 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 2191 | 1914 | 25.993 | 37.178 | 4.419 | 116.386 | 53.215 | 120.805 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-wasm | yes | 3 | 2191 | 1914 | 208.000 | 276.000 | 25.000 | 971.000 | 487.000 | 996.000 |
| fix-bug-three-bugs-two-files | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 2191 | 1914 | 26.797 | 44.073 | 9162.573 | 832.951 | 762.081 | 9995.524 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | c-reference | no | 3 | 789 | 817 | 0.300 | 0.105 | 13.986 | 8.984 | 8.579 | 22.970 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop | no | 3 | 789 | 817 | 24.724 | 25.661 | 1.604 | 80.038 | 29.653 | 81.642 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-wasm | no | 3 | 789 | 817 | 223.000 | 187.000 | 13.000 | 691.000 | 281.000 | 704.000 |
| follow-instructions-aligned-table | no | femtoclaw | 1 | cx-old-loop (record) | no | 3 | 789 | 817 | 26.264 | 25.174 | 5715.020 | 613.254 | 561.816 | 6328.274 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | c-reference | no | 4 | 1296 | 1265 | 0.453 | 0.106 | 20.835 | 8.750 | 8.191 | 29.585 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1296 | 1265 | 33.284 | 36.732 | 1.523 | 105.251 | 35.235 | 106.774 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-wasm | no | 4 | 1296 | 1265 | 296.000 | 348.000 | 10.000 | 983.000 | 339.000 | 993.000 |
| follow-instructions-aligned-table | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1296 | 1265 | 34.021 | 38.114 | 8066.193 | 863.929 | 791.794 | 8930.122 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | c-reference | no | 5 | 2002 | 1344 | 0.538 | 0.131 | 27.383 | 15.354 | 14.685 | 42.737 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-old-loop | no | 5 | 2002 | 1344 | 40.495 | 41.248 | 3.062 | 115.146 | 33.403 | 118.208 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-wasm | no | 5 | 2002 | 1344 | 387.000 | 386.000 | 22.000 | 1118.000 | 345.000 | 1140.000 |
| follow-instructions-aligned-table | no | femtoclaw | 3 | cx-old-loop (record) | no | 5 | 2002 | 1344 | 43.533 | 58.517 | 9376.838 | 2204.879 | 2102.829 | 11581.717 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | c-reference | yes | 3 | 837 | 303 | 0.282 | 0.074 | 14.621 | 5.762 | 5.406 | 20.383 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 837 | 303 | 24.674 | 14.836 | 1.688 | 59.833 | 20.323 | 61.521 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-wasm | yes | 3 | 837 | 303 | 210.000 | 126.000 | 11.000 | 578.000 | 242.000 | 589.000 |
| follow-instructions-change-version-only | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 837 | 303 | 26.028 | 18.597 | 2897.963 | 1204.426 | 1159.801 | 4102.389 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | c-reference | yes | 3 | 837 | 269 | 0.309 | 0.101 | 15.738 | 5.119 | 4.709 | 20.857 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 837 | 269 | 24.260 | 13.833 | 1.981 | 57.836 | 19.743 | 59.817 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-wasm | yes | 3 | 837 | 269 | 179.000 | 113.000 | 13.000 | 496.000 | 204.000 | 509.000 |
| follow-instructions-change-version-only | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 837 | 269 | 40.884 | 23.191 | 3752.876 | 671.932 | 607.857 | 4424.808 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | c-reference | yes | 3 | 837 | 307 | 0.295 | 0.078 | 14.706 | 4.570 | 4.197 | 19.276 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 837 | 307 | 24.116 | 15.016 | 2.135 | 60.672 | 21.540 | 62.807 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-wasm | yes | 3 | 837 | 307 | 200.000 | 156.000 | 15.000 | 588.000 | 232.000 | 603.000 |
| follow-instructions-change-version-only | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 837 | 307 | 34.715 | 20.453 | 3238.462 | 1047.049 | 991.881 | 4285.511 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | c-reference | yes | 3 | 1402 | 978 | 0.322 | 0.087 | 14.821 | 6.123 | 5.714 | 20.944 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1402 | 978 | 24.898 | 25.792 | 2.592 | 104.156 | 53.466 | 106.748 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1402 | 978 | 147.000 | 162.000 | 11.000 | 566.000 | 257.000 | 577.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1402 | 978 | 28.229 | 40.733 | 5663.244 | 712.785 | 643.823 | 6376.029 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | c-reference | yes | 3 | 1392 | 942 | 0.347 | 0.106 | 16.667 | 5.201 | 4.748 | 21.868 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1392 | 942 | 24.019 | 29.258 | 2.540 | 84.447 | 31.170 | 86.987 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1392 | 942 | 172.000 | 155.000 | 10.000 | 566.000 | 239.000 | 576.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1392 | 942 | 25.727 | 25.629 | 5640.111 | 642.685 | 591.329 | 6282.796 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | c-reference | yes | 3 | 1392 | 941 | 0.299 | 0.080 | 15.088 | 4.952 | 4.573 | 20.040 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1392 | 941 | 24.778 | 27.512 | 2.537 | 102.629 | 50.339 | 105.166 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1392 | 941 | 158.000 | 171.000 | 12.000 | 598.000 | 269.000 | 610.000 |
| follow-instructions-clamp-signature | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1392 | 941 | 25.735 | 26.540 | 5518.327 | 661.132 | 608.857 | 6179.459 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | c-reference | no | 4 | 1869 | 1563 | 0.395 | 0.133 | 20.062 | 10.876 | 10.348 | 30.938 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop | no | 4 | 1869 | 1563 | 33.046 | 34.777 | 3.142 | 98.628 | 30.805 | 101.770 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-wasm | no | 4 | 1869 | 1563 | 211.000 | 209.000 | 12.000 | 660.000 | 240.000 | 672.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 1 | cx-old-loop (record) | no | 4 | 1869 | 1563 | 34.554 | 36.092 | 10124.695 | 844.442 | 773.796 | 10969.137 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | c-reference | no | 6 | 3561 | 2371 | 0.631 | 0.200 | 28.470 | 13.962 | 13.131 | 42.432 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-old-loop | no | 6 | 3561 | 2371 | 56.567 | 58.896 | 2.990 | 161.214 | 45.751 | 164.204 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-wasm | no | 6 | 3561 | 2371 | 344.000 | 382.000 | 17.000 | 1068.000 | 342.000 | 1085.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 2 | cx-old-loop (record) | no | 6 | 3561 | 2371 | 51.255 | 59.572 | 16343.372 | 1271.046 | 1160.219 | 17614.418 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | c-reference | no | 6 | 4081 | 1975 | 0.640 | 0.170 | 27.920 | 17.737 | 16.927 | 45.657 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-old-loop | no | 6 | 4081 | 1975 | 51.237 | 50.873 | 2.832 | 138.136 | 36.026 | 140.968 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-wasm | no | 6 | 4081 | 1975 | 359.000 | 363.000 | 19.000 | 1037.000 | 315.000 | 1056.000 |
| follow-instructions-report-from-spec | no | femtoclaw | 3 | cx-old-loop (record) | no | 6 | 4081 | 1975 | 52.312 | 53.830 | 15275.129 | 1294.013 | 1187.871 | 16569.142 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | c-reference | no | 5 | 2028 | 1438 | 0.550 | 0.160 | 26.062 | 9.755 | 9.045 | 35.817 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop | no | 5 | 2028 | 1438 | 48.559 | 40.275 | 3.057 | 126.157 | 37.323 | 129.214 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-wasm | no | 5 | 2028 | 1438 | 377.000 | 383.000 | 22.000 | 1101.000 | 341.000 | 1123.000 |
| follow-instructions-squares-csv | no | femtoclaw | 1 | cx-old-loop (record) | no | 5 | 2028 | 1438 | 42.185 | 43.325 | 9008.857 | 1056.484 | 970.974 | 10065.341 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | c-reference | no | 4 | 1231 | 1209 | 0.416 | 0.099 | 19.685 | 9.486 | 8.971 | 29.171 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-old-loop | no | 4 | 1231 | 1209 | 34.548 | 37.516 | 1.708 | 106.465 | 34.401 | 108.173 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-wasm | no | 4 | 1231 | 1209 | 254.000 | 231.000 | 11.000 | 808.000 | 323.000 | 819.000 |
| follow-instructions-squares-csv | no | femtoclaw | 2 | cx-old-loop (record) | no | 4 | 1231 | 1209 | 53.643 | 39.509 | 7855.079 | 919.301 | 826.149 | 8774.380 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | c-reference | no | 3 | 1135 | 1029 | 0.369 | 0.126 | 19.138 | 10.674 | 10.179 | 29.812 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-old-loop | no | 3 | 1135 | 1029 | 24.918 | 30.830 | 2.239 | 86.645 | 30.897 | 88.884 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-wasm | no | 3 | 1135 | 1029 | 177.000 | 174.000 | 12.000 | 625.000 | 274.000 | 637.000 |
| follow-instructions-squares-csv | no | femtoclaw | 3 | cx-old-loop (record) | no | 3 | 1135 | 1029 | 33.970 | 27.763 | 5854.657 | 643.358 | 581.625 | 6498.015 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | c-reference | yes | 3 | 1059 | 651 | 0.295 | 0.120 | 14.967 | 5.652 | 5.237 | 20.619 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1059 | 651 | 23.659 | 22.704 | 2.150 | 68.289 | 21.926 | 70.439 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1059 | 651 | 160.000 | 151.000 | 10.000 | 525.000 | 214.000 | 535.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1059 | 651 | 28.706 | 39.078 | 6125.801 | 1088.352 | 1020.568 | 7214.153 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | c-reference | yes | 3 | 1059 | 613 | 0.335 | 0.099 | 14.201 | 5.231 | 4.797 | 19.432 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1059 | 613 | 24.271 | 22.795 | 1.481 | 67.295 | 20.229 | 68.776 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1059 | 613 | 200.000 | 196.000 | 10.000 | 597.000 | 201.000 | 607.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1059 | 613 | 29.075 | 24.708 | 5365.819 | 616.849 | 563.066 | 5982.668 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | c-reference | yes | 3 | 1059 | 609 | 0.308 | 0.098 | 14.005 | 4.891 | 4.485 | 18.896 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1059 | 609 | 25.125 | 23.873 | 2.400 | 68.025 | 19.027 | 70.425 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1059 | 609 | 166.000 | 158.000 | 9.000 | 496.000 | 172.000 | 505.000 |
| organize-files-change-setting-in-config | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1059 | 609 | 26.810 | 25.365 | 4972.472 | 591.895 | 539.720 | 5564.367 |
| organize-files-copy-template | no | femtoclaw | 1 | c-reference | yes | 4 | 1764 | 565 | 0.458 | 0.117 | 19.792 | 6.353 | 5.778 | 26.145 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 1764 | 565 | 36.465 | 24.622 | 3.113 | 84.013 | 22.926 | 87.126 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-wasm | yes | 4 | 1764 | 565 | 204.000 | 132.000 | 11.000 | 511.000 | 175.000 | 522.000 |
| organize-files-copy-template | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 1764 | 565 | 36.399 | 26.277 | 4476.731 | 732.803 | 670.127 | 5209.534 |
| organize-files-copy-template | no | femtoclaw | 2 | c-reference | yes | 4 | 1643 | 572 | 0.426 | 0.119 | 19.225 | 5.683 | 5.138 | 24.908 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-old-loop | yes | 4 | 1643 | 572 | 33.965 | 20.934 | 2.924 | 75.731 | 20.832 | 78.655 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-wasm | yes | 4 | 1643 | 572 | 225.000 | 158.000 | 13.000 | 612.000 | 229.000 | 625.000 |
| organize-files-copy-template | no | femtoclaw | 2 | cx-old-loop (record) | yes | 4 | 1643 | 572 | 37.239 | 24.887 | 4314.998 | 714.072 | 651.946 | 5029.070 |
| organize-files-copy-template | no | femtoclaw | 3 | c-reference | yes | 3 | 944 | 453 | 0.347 | 0.082 | 14.493 | 4.693 | 4.264 | 19.186 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 944 | 453 | 24.701 | 18.082 | 2.124 | 62.107 | 19.324 | 64.231 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-wasm | yes | 3 | 944 | 453 | 261.000 | 168.000 | 15.000 | 726.000 | 297.000 | 741.000 |
| organize-files-copy-template | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 944 | 453 | 29.579 | 17.163 | 3298.810 | 609.402 | 562.660 | 3908.212 |
| organize-files-move-function | no | femtoclaw | 1 | c-reference | yes | 3 | 1023 | 635 | 0.313 | 0.106 | 15.054 | 5.733 | 5.314 | 20.787 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1023 | 635 | 24.049 | 17.926 | 2.186 | 68.956 | 26.981 | 71.142 |
| organize-files-move-function | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1023 | 635 | 168.000 | 126.000 | 11.000 | 536.000 | 242.000 | 547.000 |
| organize-files-move-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1023 | 635 | 26.692 | 18.760 | 4056.449 | 580.791 | 535.339 | 4637.240 |
| organize-files-move-function | no | femtoclaw | 2 | c-reference | yes | 3 | 1023 | 640 | 0.343 | 0.087 | 14.879 | 5.167 | 4.737 | 20.046 |
| organize-files-move-function | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1023 | 640 | 25.318 | 21.048 | 2.532 | 75.172 | 28.806 | 77.704 |
| organize-files-move-function | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1023 | 640 | 162.000 | 148.000 | 13.000 | 526.000 | 216.000 | 539.000 |
| organize-files-move-function | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1023 | 640 | 27.997 | 22.503 | 4458.709 | 605.002 | 554.502 | 5063.711 |
| organize-files-move-function | no | femtoclaw | 3 | c-reference | yes | 3 | 1059 | 782 | 0.333 | 0.109 | 15.574 | 5.233 | 4.791 | 20.807 |
| organize-files-move-function | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1059 | 782 | 24.930 | 26.437 | 2.781 | 82.057 | 30.690 | 84.838 |
| organize-files-move-function | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1059 | 782 | 155.000 | 153.000 | 12.000 | 535.000 | 227.000 | 547.000 |
| organize-files-move-function | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1059 | 782 | 28.014 | 26.470 | 4878.812 | 624.072 | 569.588 | 5502.884 |
| organize-files-rename-global | no | femtoclaw | 1 | c-reference | yes | 3 | 1242 | 855 | 0.332 | 0.094 | 14.574 | 5.113 | 4.687 | 19.687 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1242 | 855 | 28.335 | 25.154 | 2.102 | 82.821 | 29.332 | 84.923 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1242 | 855 | 158.000 | 163.000 | 9.000 | 553.000 | 232.000 | 562.000 |
| organize-files-rename-global | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1242 | 855 | 29.844 | 29.384 | 5231.745 | 624.904 | 565.676 | 5856.649 |
| organize-files-rename-global | no | femtoclaw | 2 | c-reference | yes | 3 | 1242 | 872 | 0.312 | 0.102 | 16.617 | 5.822 | 5.408 | 22.439 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1242 | 872 | 23.747 | 24.684 | 2.154 | 74.560 | 26.129 | 76.714 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1242 | 872 | 185.000 | 174.000 | 9.000 | 593.000 | 234.000 | 602.000 |
| organize-files-rename-global | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1242 | 872 | 34.851 | 40.287 | 5589.182 | 773.044 | 697.906 | 6362.226 |
| organize-files-rename-global | no | femtoclaw | 3 | c-reference | yes | 3 | 1280 | 864 | 0.337 | 0.093 | 14.159 | 5.064 | 4.634 | 19.223 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1280 | 864 | 25.858 | 27.013 | 1.869 | 78.640 | 25.769 | 80.509 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1280 | 864 | 566.000 | 369.000 | 18.000 | 1426.000 | 491.000 | 1444.000 |
| organize-files-rename-global | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1280 | 864 | 43.648 | 26.491 | 5334.256 | 641.806 | 571.667 | 5976.062 |
| organize-files-split-into-library | no | femtoclaw | 1 | c-reference | yes | 4 | 3833 | 1473 | 0.515 | 0.135 | 20.361 | 14.056 | 13.406 | 34.417 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 3833 | 1473 | 31.612 | 39.337 | 4.807 | 119.364 | 48.415 | 124.171 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-wasm | yes | 4 | 3833 | 1473 | 259.000 | 293.000 | 21.000 | 1004.000 | 452.000 | 1025.000 |
| organize-files-split-into-library | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 3833 | 1473 | 46.244 | 40.538 | 7727.495 | 992.135 | 905.353 | 8719.630 |
| organize-files-split-into-library | no | femtoclaw | 2 | c-reference | yes | 3 | 2363 | 1339 | 0.361 | 0.111 | 14.130 | 9.615 | 9.143 | 23.745 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 2363 | 1339 | 25.527 | 30.363 | 3.188 | 103.850 | 47.960 | 107.038 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-wasm | yes | 3 | 2363 | 1339 | 233.000 | 226.000 | 18.000 | 1185.000 | 726.000 | 1203.000 |
| organize-files-split-into-library | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 2363 | 1339 | 26.392 | 36.941 | 6431.920 | 724.463 | 661.130 | 7156.383 |
| organize-files-split-into-library | no | femtoclaw | 3 | c-reference | yes | 3 | 2363 | 1255 | 0.427 | 0.089 | 15.912 | 9.690 | 9.174 | 25.602 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 2363 | 1255 | 26.245 | 31.980 | 3.170 | 105.639 | 47.414 | 108.809 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-wasm | yes | 3 | 2363 | 1255 | 408.000 | 368.000 | 23.000 | 1673.000 | 897.000 | 1696.000 |
| organize-files-split-into-library | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 2363 | 1255 | 25.123 | 33.182 | 6061.169 | 740.112 | 681.807 | 6801.281 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | c-reference | yes | 4 | 4849 | 1765 | 0.589 | 0.135 | 28.526 | 8.372 | 7.648 | 36.898 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop | yes | 4 | 4849 | 1765 | 41.976 | 62.662 | 7.802 | 189.583 | 84.945 | 197.385 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-wasm | yes | 4 | 4849 | 1765 | 494.000 | 503.000 | 42.000 | 2402.000 | 1405.000 | 2444.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 1 | cx-old-loop (record) | yes | 4 | 4849 | 1765 | 43.981 | 48.266 | 11299.843 | 1125.153 | 1032.906 | 12424.996 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | c-reference | yes | 3 | 3122 | 1621 | 0.350 | 0.100 | 14.322 | 5.280 | 4.830 | 19.602 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 3122 | 1621 | 27.616 | 48.314 | 3.055 | 132.209 | 56.279 | 135.264 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-wasm | yes | 3 | 3122 | 1621 | 1160.000 | 1553.000 | 175.000 | 4665.000 | 1952.000 | 4840.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 3122 | 1621 | 26.304 | 46.422 | 9596.850 | 788.346 | 715.620 | 10385.196 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | c-reference | yes | 4 | 4868 | 1706 | 0.650 | 0.132 | 20.757 | 5.286 | 4.504 | 26.043 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-old-loop | yes | 4 | 4868 | 1706 | 33.253 | 41.371 | 6.517 | 126.624 | 52.000 | 133.141 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-wasm | yes | 4 | 4868 | 1706 | 416.000 | 483.000 | 52.000 | 1702.000 | 803.000 | 1754.000 |
| run-and-debug-calendar-tests | no | femtoclaw | 3 | cx-old-loop (record) | yes | 4 | 4868 | 1706 | 37.344 | 45.678 | 10845.130 | 1054.143 | 971.121 | 11899.273 |
| run-and-debug-compile-error | no | femtoclaw | 1 | c-reference | yes | 3 | 1506 | 695 | 0.328 | 0.108 | 15.573 | 7.205 | 6.769 | 22.778 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1506 | 695 | 23.965 | 22.362 | 2.595 | 75.979 | 29.652 | 78.574 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1506 | 695 | 332.000 | 398.000 | 35.000 | 1260.000 | 530.000 | 1295.000 |
| run-and-debug-compile-error | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1506 | 695 | 24.986 | 27.546 | 5315.590 | 665.779 | 613.247 | 5981.369 |
| run-and-debug-compile-error | no | femtoclaw | 2 | c-reference | yes | 3 | 1309 | 620 | 0.398 | 0.115 | 26.648 | 6.235 | 5.722 | 32.883 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1309 | 620 | 24.878 | 21.989 | 2.198 | 76.464 | 29.597 | 78.662 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1309 | 620 | 374.000 | 334.000 | 24.000 | 1267.000 | 559.000 | 1291.000 |
| run-and-debug-compile-error | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1309 | 620 | 26.306 | 21.979 | 5999.272 | 627.921 | 579.636 | 6627.193 |
| run-and-debug-compile-error | no | femtoclaw | 3 | c-reference | yes | 3 | 1320 | 696 | 0.298 | 0.106 | 15.571 | 5.080 | 4.676 | 20.651 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1320 | 696 | 26.202 | 22.731 | 2.627 | 80.163 | 31.230 | 82.790 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1320 | 696 | 267.000 | 294.000 | 18.000 | 976.000 | 415.000 | 994.000 |
| run-and-debug-compile-error | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1320 | 696 | 27.728 | 22.244 | 5214.587 | 650.545 | 600.573 | 5865.132 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | c-reference | yes | 3 | 1727 | 868 | 0.321 | 0.079 | 14.980 | 4.981 | 4.581 | 19.961 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1727 | 868 | 24.520 | 24.565 | 1.994 | 87.082 | 37.997 | 89.076 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1727 | 868 | 173.000 | 166.000 | 11.000 | 645.000 | 306.000 | 656.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1727 | 868 | 26.820 | 33.659 | 8012.626 | 724.387 | 663.908 | 8737.013 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | c-reference | yes | 3 | 1719 | 902 | 0.325 | 0.073 | 15.325 | 5.236 | 4.838 | 20.561 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1719 | 902 | 25.396 | 25.201 | 2.333 | 85.975 | 35.378 | 88.308 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1719 | 902 | 238.000 | 219.000 | 13.000 | 808.000 | 351.000 | 821.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1719 | 902 | 27.913 | 25.995 | 6497.820 | 775.786 | 721.878 | 7273.606 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | c-reference | yes | 3 | 1692 | 894 | 0.290 | 0.089 | 14.048 | 5.134 | 4.755 | 19.182 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1692 | 894 | 23.900 | 25.127 | 2.548 | 84.956 | 35.929 | 87.504 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1692 | 894 | 319.000 | 267.000 | 25.000 | 1154.000 | 568.000 | 1179.000 |
| run-and-debug-failing-self-test | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1692 | 894 | 38.409 | 26.450 | 6869.545 | 711.536 | 646.677 | 7581.081 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | c-reference | yes | 3 | 1592 | 602 | 0.404 | 0.112 | 15.743 | 5.026 | 4.510 | 20.769 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1592 | 602 | 24.464 | 20.518 | 2.429 | 77.772 | 32.790 | 80.201 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1592 | 602 | 171.000 | 124.000 | 12.000 | 576.000 | 281.000 | 588.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1592 | 602 | 24.759 | 21.989 | 6795.575 | 640.093 | 593.345 | 7435.668 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | c-reference | yes | 3 | 1595 | 521 | 0.314 | 0.082 | 13.536 | 5.790 | 5.394 | 19.326 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1595 | 521 | 24.724 | 19.315 | 1.925 | 73.105 | 29.066 | 75.030 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1595 | 521 | 152.000 | 120.000 | 11.000 | 498.000 | 226.000 | 509.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1595 | 521 | 26.097 | 21.362 | 5314.838 | 611.137 | 563.678 | 5925.975 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | c-reference | yes | 3 | 1602 | 525 | 0.467 | 0.106 | 14.895 | 6.463 | 5.890 | 21.358 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1602 | 525 | 25.421 | 17.311 | 2.323 | 76.252 | 33.520 | 78.575 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1602 | 525 | 231.000 | 159.000 | 13.000 | 723.000 | 333.000 | 736.000 |
| run-and-debug-index-out-of-range | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1602 | 525 | 25.024 | 17.889 | 5129.346 | 624.141 | 581.228 | 5753.487 |
| write-program-fizzbuzz | no | femtoclaw | 1 | c-reference | no | 2 | 563 | 545 | 0.197 | 0.073 | 9.866 | 4.594 | 4.324 | 14.460 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop | no | 2 | 563 | 545 | 16.223 | 17.370 | 1.550 | 58.263 | 24.670 | 59.813 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-wasm | no | 2 | 563 | 545 | 99.000 | 105.000 | 10.000 | 409.000 | 205.000 | 419.000 |
| write-program-fizzbuzz | no | femtoclaw | 1 | cx-old-loop (record) | no | 2 | 563 | 545 | 24.185 | 14.847 | 4372.986 | 406.360 | 367.328 | 4779.346 |
| write-program-fizzbuzz | no | femtoclaw | 2 | c-reference | no | 2 | 563 | 545 | 0.207 | 0.071 | 11.129 | 5.090 | 4.812 | 16.219 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-old-loop | no | 2 | 563 | 545 | 16.164 | 13.873 | 1.907 | 54.153 | 24.116 | 56.060 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-wasm | no | 2 | 563 | 545 | 104.000 | 107.000 | 12.000 | 404.000 | 193.000 | 416.000 |
| write-program-fizzbuzz | no | femtoclaw | 2 | cx-old-loop (record) | no | 2 | 563 | 545 | 16.701 | 13.881 | 3805.140 | 401.925 | 371.343 | 4207.065 |
| write-program-fizzbuzz | no | femtoclaw | 3 | c-reference | no | 2 | 826 | 668 | 0.236 | 0.070 | 11.220 | 6.490 | 6.184 | 17.710 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-old-loop | no | 2 | 826 | 668 | 15.446 | 16.456 | 2.114 | 57.928 | 26.026 | 60.042 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-wasm | no | 2 | 826 | 668 | 115.000 | 105.000 | 11.000 | 443.000 | 223.000 | 454.000 |
| write-program-fizzbuzz | no | femtoclaw | 3 | cx-old-loop (record) | no | 2 | 826 | 668 | 16.868 | 15.805 | 4347.467 | 443.199 | 410.526 | 4790.666 |
| write-program-hello | no | femtoclaw | 1 | c-reference | yes | 2 | 373 | 348 | 0.191 | 0.055 | 10.231 | 4.635 | 4.389 | 14.866 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop | yes | 2 | 373 | 348 | 16.077 | 11.756 | 1.169 | 45.170 | 17.337 | 46.339 |
| write-program-hello | no | femtoclaw | 1 | cx-wasm | yes | 2 | 373 | 348 | 114.000 | 79.000 | 7.000 | 373.000 | 180.000 | 380.000 |
| write-program-hello | no | femtoclaw | 1 | cx-old-loop (record) | yes | 2 | 373 | 348 | 17.603 | 19.927 | 3033.051 | 385.307 | 347.777 | 3418.358 |
| write-program-hello | no | femtoclaw | 2 | c-reference | yes | 3 | 627 | 515 | 0.403 | 0.103 | 15.507 | 10.059 | 9.553 | 25.566 |
| write-program-hello | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 627 | 515 | 27.870 | 22.200 | 2.316 | 70.582 | 20.512 | 72.898 |
| write-program-hello | no | femtoclaw | 2 | cx-wasm | yes | 3 | 627 | 515 | 153.000 | 114.000 | 9.000 | 416.000 | 149.000 | 425.000 |
| write-program-hello | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 627 | 515 | 29.973 | 20.873 | 5723.553 | 584.025 | 533.179 | 6307.578 |
| write-program-hello | no | femtoclaw | 3 | c-reference | yes | 3 | 627 | 552 | 0.384 | 0.143 | 14.995 | 10.730 | 10.203 | 25.725 |
| write-program-hello | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 627 | 552 | 25.034 | 20.615 | 2.275 | 64.403 | 18.754 | 66.678 |
| write-program-hello | no | femtoclaw | 3 | cx-wasm | yes | 3 | 627 | 552 | 155.000 | 136.000 | 9.000 | 452.000 | 161.000 | 461.000 |
| write-program-hello | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 627 | 552 | 25.393 | 20.641 | 4699.331 | 562.187 | 516.153 | 5261.518 |
| write-program-primes-below-30 | no | femtoclaw | 1 | c-reference | no | 5 | 1669 | 1591 | 0.501 | 0.145 | 24.441 | 14.106 | 13.460 | 38.547 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop | no | 5 | 1669 | 1591 | 42.111 | 48.357 | 3.205 | 126.936 | 36.468 | 130.141 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-wasm | no | 5 | 1669 | 1591 | 246.000 | 246.000 | 14.000 | 749.000 | 257.000 | 763.000 |
| write-program-primes-below-30 | no | femtoclaw | 1 | cx-old-loop (record) | no | 5 | 1669 | 1591 | 45.319 | 47.440 | 9454.014 | 1064.793 | 972.034 | 10518.807 |
| write-program-primes-below-30 | no | femtoclaw | 2 | c-reference | no | 3 | 881 | 796 | 0.309 | 0.099 | 14.605 | 14.764 | 14.356 | 29.369 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-old-loop | no | 3 | 881 | 796 | 26.835 | 25.496 | 1.983 | 81.687 | 29.356 | 83.670 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-wasm | no | 3 | 881 | 796 | 150.000 | 154.000 | 8.000 | 494.000 | 190.000 | 502.000 |
| write-program-primes-below-30 | no | femtoclaw | 2 | cx-old-loop (record) | no | 3 | 881 | 796 | 25.104 | 31.341 | 5674.052 | 664.284 | 607.839 | 6338.336 |
| write-program-primes-below-30 | no | femtoclaw | 3 | c-reference | no | 3 | 656 | 821 | 0.324 | 0.101 | 15.233 | 9.270 | 8.845 | 24.503 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-old-loop | no | 3 | 656 | 821 | 24.596 | 25.836 | 1.958 | 78.204 | 27.772 | 80.162 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-wasm | no | 3 | 656 | 821 | 145.000 | 148.000 | 8.000 | 506.000 | 213.000 | 514.000 |
| write-program-primes-below-30 | no | femtoclaw | 3 | cx-old-loop (record) | no | 3 | 656 | 821 | 36.145 | 30.827 | 5970.846 | 991.656 | 924.684 | 6962.502 |
| write-program-sort-ints | no | femtoclaw | 1 | c-reference | no | 3 | 1198 | 1603 | 0.308 | 0.092 | 14.089 | 8.264 | 7.864 | 22.353 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop | no | 3 | 1198 | 1603 | 27.141 | 31.604 | 4.315 | 99.920 | 41.175 | 104.235 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-wasm | no | 3 | 1198 | 1603 | 150.000 | 162.000 | 13.000 | 603.000 | 291.000 | 616.000 |
| write-program-sort-ints | no | femtoclaw | 1 | cx-old-loop (record) | no | 3 | 1198 | 1603 | 98.826 | 86.052 | 9945.619 | 1550.567 | 1365.689 | 11496.186 |
| write-program-sort-ints | no | femtoclaw | 2 | c-reference | no | 2 | 1463 | 1861 | 0.235 | 0.074 | 10.087 | 5.314 | 5.005 | 15.401 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-old-loop | no | 2 | 1463 | 1861 | 17.085 | 28.071 | 4.267 | 89.500 | 44.344 | 93.767 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-wasm | no | 2 | 1463 | 1861 | 100.000 | 166.000 | 16.000 | 589.000 | 323.000 | 605.000 |
| write-program-sort-ints | no | femtoclaw | 2 | cx-old-loop (record) | no | 2 | 1463 | 1861 | 26.218 | 36.775 | 9312.441 | 679.544 | 616.551 | 9991.985 |
| write-program-sort-ints | no | femtoclaw | 3 | c-reference | no | 2 | 1475 | 1435 | 0.302 | 0.097 | 11.048 | 4.951 | 4.552 | 15.999 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-old-loop | no | 2 | 1475 | 1435 | 23.710 | 30.763 | 6.262 | 128.321 | 73.848 | 134.583 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-wasm | no | 2 | 1475 | 1435 | 105.000 | 128.000 | 18.000 | 551.000 | 318.000 | 569.000 |
| write-program-sort-ints | no | femtoclaw | 3 | cx-old-loop (record) | no | 2 | 1475 | 1435 | 22.099 | 38.592 | 6977.064 | 623.519 | 562.828 | 7600.583 |
| write-program-square-function | no | femtoclaw | 1 | c-reference | yes | 3 | 1270 | 910 | 0.441 | 0.103 | 17.026 | 5.722 | 5.178 | 22.748 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop | yes | 3 | 1270 | 910 | 25.096 | 28.686 | 2.036 | 86.539 | 32.757 | 88.575 |
| write-program-square-function | no | femtoclaw | 1 | cx-wasm | yes | 3 | 1270 | 910 | 145.000 | 152.000 | 11.000 | 522.000 | 225.000 | 533.000 |
| write-program-square-function | no | femtoclaw | 1 | cx-old-loop (record) | yes | 3 | 1270 | 910 | 33.501 | 27.613 | 5307.273 | 728.663 | 667.549 | 6035.936 |
| write-program-square-function | no | femtoclaw | 2 | c-reference | yes | 3 | 1308 | 893 | 0.315 | 0.096 | 15.793 | 5.342 | 4.931 | 21.135 |
| write-program-square-function | no | femtoclaw | 2 | cx-old-loop | yes | 3 | 1308 | 893 | 27.999 | 28.235 | 1.912 | 90.391 | 34.157 | 92.303 |
| write-program-square-function | no | femtoclaw | 2 | cx-wasm | yes | 3 | 1308 | 893 | 156.000 | 153.000 | 10.000 | 530.000 | 221.000 | 540.000 |
| write-program-square-function | no | femtoclaw | 2 | cx-old-loop (record) | yes | 3 | 1308 | 893 | 35.640 | 33.602 | 5368.832 | 669.417 | 600.175 | 6038.249 |
| write-program-square-function | no | femtoclaw | 3 | c-reference | yes | 3 | 1364 | 889 | 0.363 | 0.144 | 14.827 | 5.766 | 5.259 | 20.593 |
| write-program-square-function | no | femtoclaw | 3 | cx-old-loop | yes | 3 | 1364 | 889 | 25.487 | 26.766 | 2.413 | 82.201 | 29.948 | 84.614 |
| write-program-square-function | no | femtoclaw | 3 | cx-wasm | yes | 3 | 1364 | 889 | 147.000 | 150.000 | 9.000 | 530.000 | 233.000 | 539.000 |
| write-program-square-function | no | femtoclaw | 3 | cx-old-loop (record) | yes | 3 | 1364 | 889 | 37.107 | 47.257 | 5234.905 | 819.345 | 734.981 | 6054.250 |
