# Versioning policy

We are following [Semantic versioning](https://semver.org/) in this library

We will mark these with Git Tags

# Changes in releases

## release 2.0.0

Breaking:
- Standardizing internal folder structure int `pkg` folder.
- Renaming / moving folder "ktsets" to standard `pkg/kt_sets`
- Separating tests from the code into new folder `tests`

Fixes:
- Applying new Keytiles lib standards
  - Introducing constant `LIB_NAME`
  - Based on the above introducing constants `PACKAGE_NAME` in all packages - used as a prefix for kt_errors.Fault sources and Logging

Upgrades:
- Golang 1.26.0 is used from now

## release 1.2.0

Fixes:  
 * Set.Clear() method was fixed

New features:  
 * Set can be created with initial capacity to reduce allocations - .NewSetWithCapacity() was added
 * .Clone() method from now on also can take an optional capacity for the new clone

Breaking changes:  
-


## release 1.1.0

Initial usable release

