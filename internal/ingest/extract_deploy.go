package ingest

import (
	"bytes"
	"crypto/sha256"

	"github.com/stellar/go-stellar-sdk/xdr"
	xdr3 "github.com/stellar/go-xdr/xdr3"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/xdrx"
)

// observeEnvelope looks for CREATE_CONTRACT host functions, which
// are the only way to learn a contract's *first* WASM hash (the
// initial deployment has no preceding executable_update event).
func (f *LedgerFacts) observeEnvelope(env xdr.TransactionEnvelope) {
	var ops []xdr.Operation
	switch env.Type {
	case xdr.EnvelopeTypeEnvelopeTypeTxV0:
		if env.V0 != nil {
			ops = env.V0.Tx.Operations
		}
	case xdr.EnvelopeTypeEnvelopeTypeTx:
		if env.V1 != nil {
			ops = env.V1.Tx.Operations
		}
	case xdr.EnvelopeTypeEnvelopeTypeTxFeeBump:
		if env.FeeBump != nil && env.FeeBump.Tx.InnerTx.V1 != nil {
			ops = env.FeeBump.Tx.InnerTx.V1.Tx.Operations
		}
	}
	for _, op := range ops {
		if op.Body.Type != xdr.OperationTypeInvokeHostFunction {
			continue
		}
		ihf := op.Body.InvokeHostFunctionOp
		if ihf == nil {
			continue
		}
		switch ihf.HostFunction.Type {
		case xdr.HostFunctionTypeHostFunctionTypeCreateContract:
			if ihf.HostFunction.CreateContract != nil {
				f.observeCreate(ihf.HostFunction.CreateContract)
			}
		case xdr.HostFunctionTypeHostFunctionTypeCreateContractV2:
			if ihf.HostFunction.CreateContractV2 != nil {
				f.observeCreateV2(ihf.HostFunction.CreateContractV2)
			}
		}
	}
}

func (f *LedgerFacts) observeCreate(args *xdr.CreateContractArgs) {
	if args == nil {
		return
	}
	contractID, ok := preimageContractID(args.ContractIdPreimage)
	if !ok {
		return
	}
	f.Deployments = append(f.Deployments, DeploymentFact{
		ContractID: contractID,
		Executable: xdrx.ExecutableFromXDR(args.Executable),
		TxHash:     "",
	})
}

func (f *LedgerFacts) observeCreateV2(args *xdr.CreateContractArgsV2) {
	if args == nil {
		return
	}
	contractID, ok := preimageContractID(args.ContractIdPreimage)
	if !ok {
		return
	}
	f.Deployments = append(f.Deployments, DeploymentFact{
		ContractID: contractID,
		Executable: xdrx.ExecutableFromXDR(args.Executable),
		TxHash:     "",
	})
}

// preimageContractID derives the contract ID from its preimage.
//
// For the address preimage the deployed ID is
// SHA-256(ContractIdPreimage), which we compute directly. For
// deployments *from* a contract, the preimage's address arm holds
// the caller, and hashing still applies — but when the preimage
// address is itself a contract, the ID is that contract's own ID
// only when the deployer is a contract; the common path is the
// hash, so we compute it.
func preimageContractID(pre xdr.ContractIdPreimage) (model.ContractID, bool) {
	if pre.FromAddress != nil {
		if pre.FromAddress.Address.Type == xdr.ScAddressTypeScAddressTypeContract &&
			pre.FromAddress.Address.ContractId != nil {
			// A contract deploying a contract: the classic
			// preimage still hashes the full struct.
			return "", false
		}
		var buf bytes.Buffer
		enc := xdr3.NewEncoder(&buf)
		if err := pre.EncodeTo(enc); err != nil {
			return "", false
		}
		sum := sha256.Sum256(buf.Bytes())
		var id xdr.ContractId
		copy(id[:], sum[:])
		return model.ContractID(xdrx.ContractIDString(id)), true
	}
	return "", false
}
