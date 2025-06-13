package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/zde37/forge/builder"
	"github.com/zde37/forge/examples/proof-of-work/pkg/consensus"
	"github.com/zde37/forge/plugin"
)

var (
	totalTransactions uint64
	totalBlocks      uint64
	totalValidations uint64
	rejectedBlocks   uint64
)

func main() {
	// Parse command line flags
	var (
		numMiners       = flag.Int("miners", 4, "Number of miners")
		numTxGenerators = flag.Int("tx-generators", 3, "Number of transaction generators")
		txRate          = flag.Duration("tx-rate", 500*time.Millisecond, "Transaction generation rate per generator")
		blockInterval   = flag.Duration("block-interval", 5*time.Second, "Mining interval")
		runDuration     = flag.Duration("duration", 60*time.Second, "How long to run the simulation (0 = indefinite)")
	)
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Initialize random seed
	rand.New(rand.NewSource(time.Now().UnixNano()))

	// Initialize the system
	log.Println(strings.Repeat("=", 60))
	log.Printf("🚀 Starting Proof of Work Consensus System")
	log.Printf("⚙️  Configuration:")
	log.Printf("   - Miners: %d", *numMiners)
	log.Printf("   - Transaction Generators: %d", *numTxGenerators)
	log.Printf("   - Transaction Rate: %v per generator", *txRate)
	log.Printf("   - Block Interval: %v", *blockInterval)
	if *runDuration > 0 {
		log.Printf("   - Run Duration: %v", *runDuration)
	} else {
		log.Printf("   - Run Duration: Until interrupted (Ctrl+C)")
	}
	log.Println(strings.Repeat("=", 60))

	// 1. Create the consensus implementation
	powConsensus := consensus.NewProofOfWork(*numMiners)

	// 2. Use factory to create a pre-configured builder
	factory := builder.NewFactory()
	powBuilder := factory.CreatePoWBuilder(powConsensus)

	// 3. Build with context to start workers and initialize any plugins
	pow, err := powBuilder.BuildWithContext(ctx)
	if err != nil {
		log.Fatalf("Failed to build consensus: %v", err)
	}

	// Cast back to our ProofOfWork type to access specific methods
	powImpl, ok := pow.(*consensus.ProofOfWork)
	if !ok {
		log.Fatalf("Failed to cast consensus to ProofOfWork")
	}

	// Start consensus
	if err := powImpl.Start(ctx); err != nil {
		log.Fatalf("Failed to start PoW: %v", err)
	}
	defer powImpl.Stop()

	// Subscribe to events
	subscribeToEvents(powImpl)

	log.Println("✅ Blockchain initialized with genesis block")
	log.Println(strings.Repeat("-", 60))

	var wg sync.WaitGroup

	// Start transaction generators
	log.Printf("🔄 Starting %d transaction generators...", *numTxGenerators)
	for i := 0; i < *numTxGenerators; i++ {
		wg.Add(1)
		go transactionGenerator(ctx, &wg, powImpl, i+1, *txRate)
	}

	// Start mining coordinator
	log.Println("⛏️  Starting mining coordinator...")
	wg.Add(1)
	go miningCoordinator(ctx, &wg, powImpl, *blockInterval)

	// Start metrics reporter
	log.Println("📊 Starting metrics reporter...")
	wg.Add(1)
	go metricsReporter(ctx, &wg, powImpl)

	// Start validation monitor
	log.Println("✔️  Starting validation monitor...")
	wg.Add(1)
	go validationMonitor(ctx, &wg, powImpl)

	log.Println(strings.Repeat("=", 60))
	log.Println("🏃 System is running...")
	log.Println()

	// If duration is specified, set up timer
	if *runDuration > 0 {
		go func() {
			time.Sleep(*runDuration)
			log.Println("\n⏰ Run duration reached, initiating shutdown...")
			cancel()
		}()
	}

	// Wait for shutdown signal or context cancellation
	select {
	case <-sigChan:
		log.Println("\n🛑 Received shutdown signal...")
		cancel()
	case <-ctx.Done():
		// Already logged above if duration reached
	}

	// Wait for all goroutines to finish
	log.Println("⏳ Waiting for all operations to complete...")
	wg.Wait()

	// Print final statistics
	printFinalStats(powImpl)
	log.Println("✅ Shutdown complete")
}

func subscribeToEvents(pow *consensus.ProofOfWork) {
	eventBus := pow.GetEventBus()

	// Subscribe to block mined events
	eventBus.Subscribe([]plugin.EventType{"block.mined"}, func(ctx context.Context, event *plugin.Event) error {
		atomic.AddUint64(&totalBlocks, 1)

		blockNum := atomic.LoadUint64(&totalBlocks)
		log.Printf("⛏️  [BLOCK MINED] Block #%d mined successfully", blockNum)

		if metadata := event.Metadata; metadata != nil {
			if minerID, ok := metadata["miner_id"].(string); ok {
				log.Printf("   └─ Miner: %s", minerID)
			}
			if hashRate, ok := metadata["hash_rate"].(float64); ok {
				log.Printf("   └─ Hash rate: %.2f H/s", hashRate)
			}
			if duration, ok := metadata["duration"].(time.Duration); ok {
				log.Printf("   └─ Mining time: %v", duration)
			}
			if difficulty, ok := metadata["difficulty"].(uint64); ok {
				log.Printf("   └─ Difficulty: %d", difficulty)
			}
		}
		return nil
	})

	// Subscribe to transaction events
	eventBus.Subscribe([]plugin.EventType{"transaction.added"}, func(ctx context.Context, event *plugin.Event) error {
		atomic.AddUint64(&totalTransactions, 1)
		// Log every 10th transaction to avoid spam
		if atomic.LoadUint64(&totalTransactions)%10 == 0 {
			log.Printf("📝 [TX] Total transactions in mempool: %d", atomic.LoadUint64(&totalTransactions))
		}
		return nil
	})

	// Subscribe to validation events
	eventBus.Subscribe([]plugin.EventType{"block.validated"}, func(ctx context.Context, event *plugin.Event) error {
		atomic.AddUint64(&totalValidations, 1)
		return nil
	})

	// Subscribe to block rejection events
	eventBus.Subscribe([]plugin.EventType{"block.rejected"}, func(ctx context.Context, event *plugin.Event) error {
		atomic.AddUint64(&rejectedBlocks, 1)
		log.Printf("❌ [VALIDATION] Block rejected! Total rejections: %d", atomic.LoadUint64(&rejectedBlocks))
		return nil
	})
}

func transactionGenerator(ctx context.Context, wg *sync.WaitGroup, pow *consensus.ProofOfWork, id int, rate time.Duration) {
	defer wg.Done()

	ticker := time.NewTicker(rate)
	defer ticker.Stop()

	txTypes := []string{"Transfer", "Deploy", "Execute", "Mint", "Burn"}
	txCounter := 0

	log.Printf("   └─ Transaction Generator %d started (rate: %v)", id, rate)

	for {
		select {
		case <-ctx.Done():
			log.Printf("   └─ Transaction Generator %d stopped", id)
			return
		case <-ticker.C:
			// Generate random transaction
			txType := txTypes[rand.Intn(len(txTypes))]
			amount := rand.Intn(1000) + 1
			from := fmt.Sprintf("User%d", rand.Intn(100))
			to := fmt.Sprintf("User%d", rand.Intn(100))

			tx := fmt.Sprintf("[Gen%d-Tx%d] %s: %s -> %s (%d tokens)",
				id, txCounter, txType, from, to, amount)

			pow.AddTransaction([]byte(tx))
			txCounter++

			// Log every 25th transaction per generator
			if txCounter%25 == 0 {
				log.Printf("🔄 [TX-GEN-%d] Generated %d transactions", id, txCounter)
			}
		}
	}
}

func miningCoordinator(ctx context.Context, wg *sync.WaitGroup, pow *consensus.ProofOfWork, interval time.Duration) {
	defer wg.Done()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	miningRound := 0

	for {
		select {
		case <-ctx.Done():
			log.Println("⛏️  Mining coordinator stopped")
			return
		case <-ticker.C:
			miningRound++
			pendingTxCount := pow.GetPendingTransactionCount()

			if pendingTxCount == 0 {
				log.Printf("⏸️  [MINING-ROUND-%d] No pending transactions, skipping mining", miningRound)
				continue
			}

			log.Printf("⚡ [MINING-ROUND-%d] Starting mining with %d pending transactions",
				miningRound, pendingTxCount)

			startTime := time.Now()
			block, err := pow.MineBlock(ctx)
			duration := time.Since(startTime)

			if err != nil {
				if ctx.Err() != nil {
					return // Context cancelled
				}
				log.Printf("❌ [MINING-ROUND-%d] Mining failed after %v: %v",
					miningRound, duration, err)
			} else if block != nil {
				log.Printf("✅ [MINING-ROUND-%d] Block mined successfully in %v",
					miningRound, duration)
				log.Printf("   └─ Block Hash: %s", formatHash(block.GetHashString()))
				log.Printf("   └─ Block Index: %d", block.GetIndex())
				log.Printf("   └─ Transactions: %d", len(block.GetTransactions()))
				log.Printf("   └─ Nonce: %d", block.GetNonce())
			}
		}
	}
}

func validationMonitor(ctx context.Context, wg *sync.WaitGroup, pow *consensus.ProofOfWork) {
	defer wg.Done()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("✔️  Validation monitor stopped")
			return
		case <-ticker.C:
			log.Println("🔍 [VALIDATION] Running chain validation...")
			startTime := time.Now()

			if err := pow.ValidateChain(ctx); err != nil {
				log.Printf("❌ [VALIDATION] Chain validation failed: %v", err)
			} else {
				duration := time.Since(startTime)
				chain := pow.GetChain()
				log.Printf("✅ [VALIDATION] Chain is valid (length: %d, validated in %v)",
					len(chain), duration)
			}
		}
	}
}

func metricsReporter(ctx context.Context, wg *sync.WaitGroup, pow *consensus.ProofOfWork) {
	defer wg.Done()

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	startTime := time.Now()

	for {
		select {
		case <-ctx.Done():
			log.Println("📊 Metrics reporter stopped")
			return
		case <-ticker.C:
			uptime :=                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  time.Since(startTime)
			chain := pow.GetChain()

			log.Println(strings.Repeat("-", 60))
			log.Println("📊 [METRICS] System Statistics:")
			log.Printf("   ├─ Uptime: %v", uptime.Round(time.Second))
			log.Printf("   ├─ Blockchain Height: %d blocks", len(chain))
			log.Printf("   ├─ Total Transactions: %d", atomic.LoadUint64(&totalTransactions))
			log.Printf("   ├─ Pending Transactions: %d", pow.GetPendingTransactionCount())
			log.Printf("   ├─ Current Difficulty: %d", pow.GetCurrentDifficulty())
			log.Printf("   ├─ Average Block Time: %v", pow.GetAverageBlockTime())
			log.Printf("   ├─ Estimated Hash Rate: %.2f H/s", pow.GetHashRate())
			log.Printf("   ├─ Blocks Validated: %d", atomic.LoadUint64(&totalValidations))
			log.Printf("   └─ Blocks Rejected: %d", atomic.LoadUint64(&rejectedBlocks))
			log.Println(strings.Repeat("-", 60))
		}
	}
}

func printFinalStats(pow *consensus.ProofOfWork) {
	chain := pow.GetChain()

	log.Println()
	log.Println(strings.Repeat("=", 60))
	log.Println("📈 FINAL STATISTICS:")
	log.Println(strings.Repeat("=", 60))
	log.Printf("   Total Blocks Mined: %d", len(chain)-1) // Minus genesis
	log.Printf("   Total Transactions Processed: %d", atomic.LoadUint64(&totalTransactions))
	log.Printf("   Total Validations: %d", atomic.LoadUint64(&totalValidations))
	log.Printf("   Total Rejected Blocks: %d", atomic.LoadUint64(&rejectedBlocks))
	log.Printf("   Final Difficulty: %d", pow.GetCurrentDifficulty())
	log.Printf("   Average Block Time: %v", pow.GetAverageBlockTime())
	log.Printf("   Final Hash Rate: %.2f H/s", pow.GetHashRate())

	if len(chain) > 1 {
		lastBlock := chain[len(chain)-1]
		log.Printf("   Last Block Hash: %s", formatHash(lastBlock.GetHashString()))
		log.Printf("   Last Block Index: %d", lastBlock.GetIndex())
	}

	log.Println(strings.Repeat("=", 60))
}

func formatHash(hash string) string {
	if len(hash) > 16 {
		return hash[:8] + "..." + hash[len(hash)-8:]
	}
	return hash
}