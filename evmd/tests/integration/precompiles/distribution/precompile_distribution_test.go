package distribution

import (
	"flag"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	evm "github.com/cosmos/evm"
	"github.com/cosmos/evm/evmd/tests/integration"
	"github.com/cosmos/evm/tests/integration/precompiles/distribution"
	testapp "github.com/cosmos/evm/testutil/app"
)

// The community pool of this application is held by x/protocolpool, which
// disables the x/distribution community pool messages and query. The methods of
// the distribution precompile built on them (fundCommunityPool, communityPool)
// revert, so their tests do not apply and are skipped.
const communityPoolSkipReason = "the community pool is held by x/protocolpool: the distribution precompile's fundCommunityPool and communityPool revert"

var (
	// Suite methods that only test the community pool.
	communityPoolTests = map[string]bool{"TestFundCommunityPool": true, "TestCommunityPool": true}
	// Table cases of other suite methods that use the community pool.
	communityPoolCases = regexp.MustCompile(`/pass_-_fund_(multi_coins_)?community_pool_transaction$`)
	// Specs of the integration suite that use the community pool.
	communityPoolSpecs = `Execute FundCommunityPool transaction|community pool coins`
)

// precompileTestSuite is the upstream suite, skipping what uses the community pool.
type precompileTestSuite struct {
	*distribution.PrecompileTestSuite
}

func (s *precompileTestSuite) BeforeTest(_, testName string) {
	if communityPoolTests[testName] {
		s.T().Skip(communityPoolSkipReason)
	}
}

func (s *precompileTestSuite) SetupSubTest() {
	if communityPoolCases.MatchString(s.T().Name()) {
		s.T().Skip(communityPoolSkipReason)
	}
}

func TestDistributionPrecompileTestSuite(t *testing.T) {
	create := testapp.ToEvmAppCreator[evm.DistributionPrecompileApp](integration.CreateEvmd, "evm.DistributionPrecompileApp")
	s := distribution.NewPrecompileTestSuite(create)
	suite.Run(t, &precompileTestSuite{s})
}

func TestDistributionPrecompileIntegrationTestSuite(t *testing.T) {
	t.Logf("skipping specs matching %q: %s", communityPoolSpecs, communityPoolSkipReason)
	require.NoError(t, flag.Set("ginkgo.skip", communityPoolSpecs))
	create := testapp.ToEvmAppCreator[evm.DistributionPrecompileApp](integration.CreateEvmd, "evm.DistributionPrecompileApp")
	distribution.TestPrecompileIntegrationTestSuite(t, create)
}
