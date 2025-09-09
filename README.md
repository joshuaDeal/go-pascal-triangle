# go-pascal-triangle
Pascal's Triangle generator in go

## Usage
```
Usage of pascal:
Generates a Pascal's Triangle based on a root number and number of rows.
Usage:
  -n int
    	Set root number (default 1)
  -r int
    	Set number of rows (default 4)

```

### Example
```
$ pascal -n 5 -r 15
                                                                           5
                                                                       5       5
                                                                  5       10       5
                                                              5       15       15       5
                                                         5       20       30       20       5
                                                     5       25       50       50       25       5
                                                5       30       75       100       75       30       5
                                          5       35       105       175       175       105       35       5
                                     5       40       140       280       350       280       140       40       5
                                5       45       180       420       630       630       420       180       45       5
                         5       50       225       600       1050       1260       1050       600       225       50       5
                    5       55       275       825       1650       2310       2310       1650       825       275       55       5
             5       60       330       1100       2475       3960       4620       3960       2475       1100       330       60       5
        5       65       390       1430       3575       6435       8580       8580       6435       3575       1430       390       65       5
5       70       455       1820       5005       10010       15015       17160       15015       10010       5005       1820       455       70       5
```
