package guard

// replacedCommits identifies histories that were rewritten to remove credentials: the first commits that changed
// in each of them, so any branch or tag of the old history contains at least one. They are stored as the SHA-256
// of the commit id because this repository is public and the ids still open on GitHub for people with access.
//
// To add one: printf %s <full commit id> | sha256sum
var replacedCommits = map[string]bool{
	"de77abbbb5febf4b977f4ace141a172781f8b1462bf8e52652b3463cfd8fe49b": true,
	"f691af40fdb66c904c189f21a8be7789af38a0efe42b5141b0ec557cf862117c": true,
	"ea0470165661e56e7e582a3fa7a4dca644458d15ac94a0dfa948feede8948b0f": true,
	"e3a7dc9d755a5712d236f73ef479716aca2df1f40199c2d8c7d9a73b80d967ec": true,
	"e748577e280a0cb98a8e95c46fa919322e77ae5afda37f720ed4277f65608d8e": true,
	"503672a1f1362655d13e1cb5c9e666f439fdb00674c77791fe444920d8009d81": true,
	"71cede5cbd145679fb3a7c51104a8c7cd0060edc6320a9c71dfcbcfed58d0c3e": true,
	"0a95e4d375d07c795c1499ce4e08ce3a29a88245dd6d1b4f5b3d1a7728940d54": true,
	"0afdb4354eebf34e99dab1ad7b3aac6a8072b644425f05b2fa71095971060239": true,
	"2195b1484f82c8ca76a53ec3c933450921b69d08582a290e53beef747c34b610": true,
	"4065b3b178b42b16bd24d16a89ddb00a270ace77fd9f445eb633fcd77b7f7962": true,
	"4306e78305e43ad32c5b9dfe8ea987d48b70fe63377b800eed8026a9905ed070": true,
	"c726162a0582dedb1883ee20649c67aed7757b26db51ee60781fae9cb122ead1": true,
}
