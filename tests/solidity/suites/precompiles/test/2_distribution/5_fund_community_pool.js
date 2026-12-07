const { expect } = require('chai');
const hre = require('hardhat');
const { findEvent } = require('../common');

// The community pool of this application is held by x/protocolpool. With an
// external community pool, x/distribution disables its community pool message
// and query, so the distribution precompile's fundCommunityPool and
// communityPool revert. This test checks that they revert and move no funds.
describe('Distribution – community pool held by x/protocolpool', function () {
    const DIST_ADDRESS = '0x0000000000000000000000000000000000000801';
    const GAS_LIMIT = 1_000_000;
    const QUERY_REASON = 'external community pool is enabled - use the CommunityPool query';
    const FUND_REASON = 'external community pool is enabled - use the FundCommunityPool method';

    let distribution, signer;

    before(async () => {
        [signer] = await hre.ethers.getSigners();
        distribution = await hre.ethers.getContractAt('DistributionI', DIST_ADDRESS);
    });

    async function expectRevert(promise, reason) {
        let error;
        try {
            await promise;
        } catch (e) {
            error = e;
        }
        expect(error, `must revert with "${reason}"`).to.exist;
        expect(String(error.message)).to.include(reason);
    }

    it('communityPool reverts', async function () {
        await expectRevert(distribution.communityPool(), QUERY_REASON);
    });

    it('fundCommunityPool reverts and moves no funds', async function () {
        const coin = { denom: 'atest', amount: hre.ethers.parseEther('0.01') };

        await expectRevert(
            distribution.fundCommunityPool.staticCall(signer.address, [coin], { gasLimit: GAS_LIMIT }),
            FUND_REASON
        );

        const balanceBefore = await hre.ethers.provider.getBalance(signer.address);
        let tx;
        try {
            tx = await distribution
                .connect(signer)
                .fundCommunityPool(signer.address, [coin], { gasLimit: GAS_LIMIT });
        } catch (e) {
            // Rejected before inclusion: nothing was charged.
            expect(String(e.message)).to.include(FUND_REASON);
            expect(await hre.ethers.provider.getBalance(signer.address)).to.equal(balanceBefore);
            return;
        }

        let receipt;
        try {
            receipt = await tx.wait();
        } catch (e) {
            receipt = e.receipt; // ethers rejects the wait of a reverted transaction
        }
        expect(receipt, 'the transaction must be included').to.exist;
        expect(receipt.status).to.equal(0, 'the transaction must revert');
        expect(findEvent(receipt.logs, distribution.interface, 'FundCommunityPool')).to.not.exist;

        const balanceAfter = await hre.ethers.provider.getBalance(signer.address);
        const fee = receipt.gasUsed * receipt.gasPrice;
        expect(balanceAfter).to.equal(balanceBefore - fee, 'only the fee is charged');
    });
});
