package main

import (
	"fmt"
	"reflect"
	"github.com/linxGnu/gosmpp/data"
	"github.com/linxGnu/gosmpp/pdu"
	"github.com/linxGnu/gosmpp"
)

func main() {
	// Check gosmpp package
	fmt.Println("\n=== GOSMPP Package symbols ===")
	var _ = gosmpp.Auth{} 
	
	// Check data package constants (Compilation Check)
	// If these fail, we will see compiler errors. 
	// We comment them out if we want runtime info, but we want COMPILER info now.
	// Actually, we can try to print them.
	// We suspect TONAlphanumeric doesn't exist.
	
	// var _ = data.TONAlphanumeric // Let's try to see if this compiles? No, likely not.
	// We will try standard names
	// var _ = data.TON_ALPHANUMERIC
	
	fmt.Printf("MCS_GSM7BIT: %v\n", data.MCS_GSM7BIT) // Likely exists
	// fmt.Printf("TONInternational: %v\n", data.TONInternational) 
	
	// To avoid unused import, just print usage of imported pkg
	fmt.Printf("Data Pkg: %v\n", data.MCS_Latin1)
	
	// Create a session object? No, strict signature.
	// We'll rely on SubmitSM reflection primarily as that was the main error (SourceAddr).
	
	s := pdu.NewSubmitSM()
	
	// Print Type
	fmt.Printf("SubmitSM Type: %T\n", s)
	
	// Use reflection on the INTERFACE value to see underlying type
	val := reflect.ValueOf(s)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	t := val.Type()
	
	fmt.Printf("Underlying Struct: %s\n", t.Name())
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			fmt.Printf("Field: %s %s\n", f.Name, f.Type)
		}
	}
	
	// Check SourceAddr value specifically if we can cast
	// In v0.3.1 it might be *pdu.SubmitSM
	if sm, ok := s.(*pdu.SubmitSM); ok {
		fmt.Println("Cast to *pdu.SubmitSM successful")
		fmt.Printf("SourceAddr Field Type: %T\n", sm.SourceAddr)
		
		// Inspect SourceAddr type fields
		saVal := reflect.ValueOf(sm.SourceAddr)
		saType := saVal.Type()
		fmt.Printf("SourceAddr Struct: %s\n", saType.Name())
		if saType.Kind() == reflect.Struct {
			for i := 0; i < saType.NumField(); i++ {
				f := saType.Field(i)
				fmt.Printf("  SA Field: %s %s\n", f.Name, f.Type)
			}
		}
	}
}
