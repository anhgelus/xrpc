package internal

import "flag"

var IsOnCI = flag.Bool("xrpc.ci", false, "if the test is running on CI")
