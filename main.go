package main
package main

import (
	"fmt"
	"net/http"
	"time"
)

type Login struct{
	HashedPassword string
	SessionToken string
	CSRFToken string
}