package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Error-correcting parity for deduplicated objects.
//
// Scheme: systematic Reed-Solomon over GF(2^8) applied to groups of
// objects ("shards" 0..k-1), with m additional parity shards
// (k..k+m-1) computed byte-wise over the group zero-padded to the
// length of its largest member. Any k of the k+m shards reconstruct
// the whole group, so up to m shards per group may be missing or
// corrupt (counting data and parity shards together) and still be
// rebuilt. Rebuilt members are truncated to their recorded lengths
// and written back only through Replace, which re-checks the SHA-256
// before atomically renaming over the corrupt file: parity can never
// silently install wrong bytes at a hash path.
//
// Defaults (used by the CLI): groups of 8 objects with 2 parity
// shards. Equal-sized members cost 2/8 = 25% extra disk per group;
// the real cost is m * (largest member size) per group, so grouping
// objects of very different sizes wastes padding. Parity lives next
// to the objects it protects, in <store root>/_parity/, as one JSON
// manifest plus one file per parity shard, each named by a group ID
// derived from its member hashes. Keeping manifests in the store
// directory means a copied store stays self-describing, and the
// hash-addressed object tree is untouched.
//
// Limits: protecting a group requires holding the group (and rebuilt
// shards) in memory, so this suits the object sizes Relic stores
// today rather than streaming multi-gigabyte shards. Parity on the
// same volume protects against bit rot and loss of individual
// objects, not against losing the volume itself. It is not a backup.
const (
	// DefaultGroupSize is the CLI default number of data shards per group.
	DefaultGroupSize = 8
	// DefaultParityCount is the CLI default number of parity shards per group.
	DefaultParityCount = 2
)

// ParityMember records one data shard's object hash and true length
// (shards are padded to the group shard size with zero bytes).
type ParityMember struct {
	Hash string `json:"hash"`
	Size int64  `json:"size"`
}

// ParityShard records one parity shard file: its index (k + position)
// and the SHA-256 of its padded bytes, checked before it is trusted
// during repair.
type ParityShard struct {
	Index int    `json:"index"`
	Hash  string `json:"hash"`
	Size  int64  `json:"size"`
}

// ParityGroup is the on-disk manifest for one parity group.
type ParityGroup struct {
	ID           string         `json:"id"`
	DataShards   int            `json:"data_shards"`
	ParityShards int            `json:"parity_shards"`
	ShardSize    int64          `json:"shard_size"`
	Members      []ParityMember `json:"members"`
	Parity       []ParityShard  `json:"parity"`
}

// RepairReport summarises one VerifyAndRepair pass.
type RepairReport struct {
	Groups         int      `json:"groups"`
	OK             int      `json:"ok"`                        // groups fully verified (and parity regenerated if repair was on)
	Repaired       []string `json:"repaired,omitempty"`        // member hashes rewritten from parity
	WouldRepair    []string `json:"would_repair,omitempty"`    // member hashes repairable, dry run only
	Unrecoverable  []string `json:"unrecoverable,omitempty"`   // member hashes that could not be rebuilt
	ParityRepaired int      `json:"parity_repaired,omitempty"` // parity shards rewritten (repair mode)
	ParityBroken   int      `json:"parity_broken,omitempty"`   // parity shards failing their hash (dry run)
	Errors         []string `json:"errors,omitempty"`          // per-group failures (e.g. unreadable manifest)
}

// HasProblems reports whether the pass found anything needing action
// or that could not be fixed.
func (r RepairReport) HasProblems() bool {
	return len(r.Repaired) > 0 || len(r.WouldRepair) > 0 ||
		len(r.Unrecoverable) > 0 || len(r.Errors) > 0 ||
		r.ParityRepaired > 0 || r.ParityBroken > 0
}

func (s *Store) parityDir() string {
	return filepath.Join(s.root, "_parity")
}

// ParityDir returns the directory holding parity manifests and shards.
func (s *Store) ParityDir() string { return s.parityDir() }

func groupID(hashes []string, k, m int) string {
	h := sha256.New()
	fmt.Fprintf(h, "relic-parity-v1 k=%d m=%d\n", k, m)
	for _, hash := range hashes {
		fmt.Fprintf(h, "%s\n", hash)
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

// CreateParity builds a parity group over hashes with parityCount
// parity shards. Every member must already exist and verify against
// its hash; parity is never computed from corrupt bytes. Re-creating
// a group with the same members and parity count is idempotent.
func (s *Store) CreateParity(hashes []string, parityCount int) (*ParityGroup, error) {
	k := len(hashes)
	if k == 0 {
		return nil, fmt.Errorf("store: parity: need at least one object")
	}
	if parityCount < 1 {
		return nil, fmt.Errorf("store: parity: need at least one parity shard, got %d", parityCount)
	}
	if k+parityCount > 255 {
		return nil, fmt.Errorf("store: parity: %d+%d shards exceeds GF(256) limit of 255", k, parityCount)
	}

	seen := make(map[string]bool, k)
	data := make([][]byte, k)
	members := make([]ParityMember, k)
	var shardSize int
	for i, hash := range hashes {
		if !validHash(hash) {
			return nil, fmt.Errorf("store: parity: invalid hash %q", hash)
		}
		if seen[hash] {
			return nil, fmt.Errorf("store: parity: duplicate hash %s", hash)
		}
		seen[hash] = true
		if err := s.Verify(hash); err != nil {
			return nil, fmt.Errorf("store: parity: member %s: %w", hash, err)
		}
		b, err := s.readObject(hash)
		if err != nil {
			return nil, fmt.Errorf("store: parity: member %s: %w", hash, err)
		}
		data[i] = b
		members[i] = ParityMember{Hash: hash, Size: int64(len(b))}
		if len(b) > shardSize {
			shardSize = len(b)
		}
	}

	parity, err := rsEncode(padShards(data, shardSize), shardSize, parityCount)
	if err != nil {
		return nil, fmt.Errorf("store: parity: encode: %w", err)
	}

	group := &ParityGroup{
		ID:           groupID(hashes, k, parityCount),
		DataShards:   k,
		ParityShards: parityCount,
		ShardSize:    int64(shardSize),
		Members:      members,
	}
	for p := 0; p < parityCount; p++ {
		group.Parity = append(group.Parity, ParityShard{
			Index: k + p,
			Hash:  hashBytes(parity[p]),
			Size:  int64(len(parity[p])),
		})
	}

	// Shards first, manifest last: the manifest is the commit point,
	// so a crash mid-create leaves at most orphaned shard files.
	dir := s.parityDir()
	for p, shard := range parity {
		if err := writeFileAtomic(dir, group.ID+".p"+itoa(p), shard); err != nil {
			return nil, fmt.Errorf("store: parity: write shard %d: %w", p, err)
		}
	}
	manifest, err := json.MarshalIndent(group, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := writeFileAtomic(dir, group.ID+".json", manifest); err != nil {
		return nil, fmt.Errorf("store: parity: write manifest: %w", err)
	}
	return group, nil
}

// CreateParityForAll creates parity groups for every object not
// already covered by an existing group, sorted by object size
// (breaking ties by hash) and grouped groupSize objects at a time so
// each group holds similarly sized shards and avoids padding waste.
// It returns only the groups created by this call, so re-running it
// after new uploads protects just the new objects instead of
// reshuffling existing groups.
func (s *Store) CreateParityForAll(groupSize, parityCount int) ([]*ParityGroup, error) {
	if groupSize <= 0 {
		groupSize = DefaultGroupSize
	}
	if parityCount <= 0 {
		parityCount = DefaultParityCount
	}
	existing, err := s.ParityGroups()
	if err != nil {
		return nil, err
	}
	covered := make(map[string]bool)
	for _, g := range existing {
		for _, mem := range g.Members {
			covered[mem.Hash] = true
		}
	}
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	type sizedHash struct {
		hash string
		size int64
	}
	var ungrouped []sizedHash
	for _, hash := range all {
		if covered[hash] {
			continue
		}
		info, err := os.Stat(s.path(hash))
		if err != nil {
			return nil, fmt.Errorf("store: parity: stat %s: %w", hash, err)
		}
		ungrouped = append(ungrouped, sizedHash{hash: hash, size: info.Size()})
	}
	sort.Slice(ungrouped, func(i, j int) bool {
		if ungrouped[i].size != ungrouped[j].size {
			return ungrouped[i].size < ungrouped[j].size
		}
		return ungrouped[i].hash < ungrouped[j].hash
	})

	hashes := make([]string, len(ungrouped))
	for i, item := range ungrouped {
		hashes[i] = item.hash
	}

	var created []*ParityGroup
	for i := 0; i < len(hashes); i += groupSize {
		end := i + groupSize
		if end > len(hashes) {
			end = len(hashes)
		}
		g, err := s.CreateParity(hashes[i:end], parityCount)
		if err != nil {
			return created, err
		}
		created = append(created, g)
	}
	return created, nil
}

// ParityGroups returns every parity manifest in the store, by ID.
func (s *Store) ParityGroups() ([]ParityGroup, error) {
	entries, err := os.ReadDir(s.parityDir())
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store: parity: read dir: %w", err)
	}
	var groups []ParityGroup
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(s.parityDir(), e.Name()))
		if err != nil {
			return nil, fmt.Errorf("store: parity: read manifest %s: %w", e.Name(), err)
		}
		var g ParityGroup
		if err := json.Unmarshal(b, &g); err != nil {
			return nil, fmt.Errorf("store: parity: manifest %s: %w", e.Name(), err)
		}
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].ID < groups[j].ID })
	return groups, nil
}

// VerifyAndRepair checks every parity group: members are verified
// against their hashes, parity shards against the manifest. Missing
// or corrupt members are rebuilt from parity when enough good shards
// remain (total erasures per group must not exceed the parity count)
// and, when repair is true, installed through Replace. With repair
// false (a dry run / verify) nothing is written and repairable
// members are reported in WouldRepair. Bad parity shards are
// regenerated from verified data in repair mode.
func (s *Store) VerifyAndRepair(repair bool) (RepairReport, error) {
	groups, err := s.ParityGroups()
	if err != nil {
		return RepairReport{}, err
	}
	report := RepairReport{Groups: len(groups)}
	for _, g := range groups {
		if err := s.verifyGroup(&g, repair, &report); err != nil {
			report.Errors = append(report.Errors, fmt.Sprintf("group %s: %v", g.ID, err))
		}
	}
	return report, nil
}

func (s *Store) verifyGroup(g *ParityGroup, repair bool, report *RepairReport) error {
	k, m := g.DataShards, g.ParityShards
	if k < 1 || m < 1 || len(g.Members) != k || len(g.Parity) != m {
		return fmt.Errorf("manifest inconsistent: k=%d m=%d members=%d parity=%d", k, m, len(g.Members), len(g.Parity))
	}
	shardSize := int(g.ShardSize)

	available := make(map[int][]byte) // shard index -> padded bytes
	var needy []int                   // member indices missing or corrupt
	for i, mem := range g.Members {
		if err := s.Verify(mem.Hash); err == nil {
			b, err := s.readObject(mem.Hash)
			if err != nil {
				return fmt.Errorf("member %s: %w", mem.Hash, err)
			}
			if int64(len(b)) != mem.Size {
				needy = append(needy, i)
				continue
			}
			available[i] = padShard(b, shardSize)
		} else {
			needy = append(needy, i)
		}
	}

	var badParity []int // positions within 0..m-1
	for p, shard := range g.Parity {
		b, err := os.ReadFile(s.parityShardPath(g, p))
		if err == nil && int64(len(b)) == shard.Size && hashBytes(b) == shard.Hash {
			available[k+p] = b
		} else {
			badParity = append(badParity, p)
		}
	}

	if len(needy) == 0 {
		// Data is good; check parity is exactly what the data encodes to.
		good := make([][]byte, k)
		for i := range good {
			good[i] = available[i]
		}
		wantParity, err := rsEncode(good, shardSize, m)
		if err != nil {
			return err
		}
		broken := 0
		for p := range wantParity {
			if hashBytes(wantParity[p]) != g.Parity[p].Hash {
				broken++
				continue
			}
			if contains(badParity, p) {
				broken++
			}
		}
		if broken == 0 {
			report.OK++
			return nil
		}
		if !repair {
			// A parity shard whose bytes differ from the encoding
			// (or from its recorded hash) is regenerated on repair.
			report.ParityBroken += broken
			return nil
		}
		for p := range wantParity {
			if err := writeFileAtomic(s.parityDir(), parityShardName(g, p), wantParity[p]); err != nil {
				return fmt.Errorf("regenerate parity shard %d: %w", p, err)
			}
		}
		report.ParityRepaired += m
		report.OK++
		return nil
	}

	if len(available) < k {
		for _, i := range needy {
			report.Unrecoverable = append(report.Unrecoverable, g.Members[i].Hash)
		}
		return nil
	}

	if !repair && len(badParity) > 0 {
		report.ParityBroken += len(badParity)
	}
	rebuilt, err := rsReconstruct(available, k, m, shardSize)
	if err != nil {
		return fmt.Errorf("reconstruct: %w", err)
	}
	allFixed := true
	for _, i := range needy {
		mem := g.Members[i]
		b := rebuilt[i][:mem.Size]
		if hashBytes(b) != mem.Hash {
			report.Unrecoverable = append(report.Unrecoverable, mem.Hash)
			allFixed = false
			continue
		}
		if !repair {
			report.WouldRepair = append(report.WouldRepair, mem.Hash)
			allFixed = false
			continue
		}
		if err := s.Replace(mem.Hash, bytes.NewReader(b)); err != nil {
			report.Unrecoverable = append(report.Unrecoverable, mem.Hash)
			allFixed = false
			report.Errors = append(report.Errors, fmt.Sprintf("group %s: replace %s: %v", g.ID, mem.Hash, err))
			continue
		}
		report.Repaired = append(report.Repaired, mem.Hash)
		available[i] = padShard(b, shardSize)
	}

	// Regenerate any broken parity shards from the now-good data.
	if repair && allFixed && len(badParity) > 0 {
		good := make([][]byte, k)
		for i := range good {
			good[i] = available[i]
		}
		wantParity, err := rsEncode(good, shardSize, m)
		if err != nil {
			return err
		}
		for _, p := range badParity {
			if err := writeFileAtomic(s.parityDir(), parityShardName(g, p), wantParity[p]); err != nil {
				return fmt.Errorf("regenerate parity shard %d: %w", p, err)
			}
		}
		report.ParityRepaired += len(badParity)
	}
	if allFixed {
		report.OK++
	}
	return nil
}

func (s *Store) parityShardPath(g *ParityGroup, p int) string {
	return filepath.Join(s.parityDir(), parityShardName(g, p))
}

func parityShardName(g *ParityGroup, p int) string {
	return g.ID + ".p" + itoa(p)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[pos:])
}

func contains(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func padShard(b []byte, size int) []byte {
	if len(b) >= size {
		return b
	}
	out := make([]byte, size)
	copy(out, b)
	return out
}

func padShards(data [][]byte, size int) [][]byte {
	out := make([][]byte, len(data))
	for i, b := range data {
		out[i] = padShard(b, size)
	}
	return out
}

// --- Reed-Solomon over GF(2^8), primitive polynomial x^8+x^4+x^3+x^2+1 (0x11d) ---

var gfExp [512]byte
var gfLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i] = byte(x)
		gfLog[byte(x)] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11d
		}
	}
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
}

func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}

func gfDiv(a, b byte) byte {
	if a == 0 {
		return 0
	}
	if b == 0 {
		panic("store: gf division by zero")
	}
	return gfExp[(int(gfLog[a])-int(gfLog[b])+255)%255]
}

func gfPow(a byte, p int) byte {
	if p == 0 {
		return 1
	}
	if a == 0 {
		return 0
	}
	return gfExp[(int(gfLog[a])*p)%255]
}

func gfInv(a byte) byte {
	if a == 0 {
		panic("store: gf inverse of zero")
	}
	return gfExp[255-int(gfLog[a])]
}

// gfMulTable returns the 256-entry multiplication table for coef,
// so encoding a shard is table lookups plus XORs.
func gfMulTable(coef byte) [256]byte {
	var t [256]byte
	for i := range t {
		t[i] = gfMul(coef, byte(i))
	}
	return t
}

// rsEncodingMatrix returns the systematic (k+m) x k encoding matrix:
// row i says how to combine data shards into shard i. It is derived
// from a Vandermonde matrix over distinct evaluation points 1..k+m
// (any k rows of which are invertible), scaled so its top k rows are
// the identity.
func rsEncodingMatrix(k, m int) ([][]byte, error) {
	n := k + m
	vm := make([][]byte, n)
	for i := range vm {
		vm[i] = make([]byte, k)
		for j := range vm[i] {
			vm[i][j] = gfPow(byte(i+1), j)
		}
	}
	top := make([][]byte, k)
	copy(top, vm[:k])
	invTop, err := gfInvertMatrix(top)
	if err != nil {
		return nil, err
	}
	enc := make([][]byte, n)
	for i := range enc {
		enc[i] = make([]byte, k)
		for j := 0; j < k; j++ {
			var acc byte
			for t := 0; t < k; t++ {
				acc ^= gfMul(vm[i][t], invTop[t][j])
			}
			enc[i][j] = acc
		}
	}
	return enc, nil
}

func gfInvertMatrix(mat [][]byte) ([][]byte, error) {
	n := len(mat)
	if n == 0 {
		return nil, fmt.Errorf("empty matrix")
	}
	aug := make([][]byte, n)
	for i := range aug {
		if len(mat[i]) != n {
			return nil, fmt.Errorf("matrix not square")
		}
		aug[i] = make([]byte, 2*n)
		copy(aug[i], mat[i])
		aug[i][n+i] = 1
	}
	for col := 0; col < n; col++ {
		pivot := -1
		for r := col; r < n; r++ {
			if aug[r][col] != 0 {
				pivot = r
				break
			}
		}
		if pivot < 0 {
			return nil, fmt.Errorf("singular matrix")
		}
		aug[col], aug[pivot] = aug[pivot], aug[col]
		inv := gfInv(aug[col][col])
		for j := range aug[col] {
			aug[col][j] = gfMul(aug[col][j], inv)
		}
		for r := 0; r < n; r++ {
			if r == col || aug[r][col] == 0 {
				continue
			}
			factor := aug[r][col]
			for j := range aug[r] {
				aug[r][j] ^= gfMul(factor, aug[col][j])
			}
		}
	}
	inv := make([][]byte, n)
	for i := range inv {
		inv[i] = make([]byte, n)
		copy(inv[i], aug[i][n:])
	}
	return inv, nil
}

// rsEncode computes the m parity shards for padded data shards.
func rsEncode(data [][]byte, shardSize, m int) ([][]byte, error) {
	k := len(data)
	enc, err := rsEncodingMatrix(k, m)
	if err != nil {
		return nil, err
	}
	parity := make([][]byte, m)
	for p := 0; p < m; p++ {
		parity[p] = make([]byte, shardSize)
		for j := 0; j < k; j++ {
			coef := enc[k+p][j]
			if coef == 0 {
				continue
			}
			table := gfMulTable(coef)
			src := padShard(data[j], shardSize)
			dst := parity[p]
			for i := 0; i < shardSize; i++ {
				dst[i] ^= table[src[i]]
			}
		}
	}
	return parity, nil
}

// rsReconstruct rebuilds all k data shards (padded) from any k
// available shards, keyed by shard index 0..k+m-1.
func rsReconstruct(available map[int][]byte, k, m, shardSize int) ([][]byte, error) {
	enc, err := rsEncodingMatrix(k, m)
	if err != nil {
		return nil, err
	}
	var idxs []int
	for idx := range available {
		idxs = append(idxs, idx)
	}
	sort.Ints(idxs)
	if len(idxs) < k {
		return nil, fmt.Errorf("need %d shards, have %d", k, len(idxs))
	}
	idxs = idxs[:k]

	sub := make([][]byte, k)
	for i, idx := range idxs {
		sub[i] = enc[idx]
	}
	inv, err := gfInvertMatrix(sub)
	if err != nil {
		return nil, err
	}

	rebuilt := make([][]byte, k)
	for j := 0; j < k; j++ {
		rebuilt[j] = make([]byte, shardSize)
		for t := 0; t < k; t++ {
			coef := inv[j][t]
			if coef == 0 {
				continue
			}
			table := gfMulTable(coef)
			src := padShard(available[idxs[t]], shardSize)
			dst := rebuilt[j]
			for i := 0; i < shardSize; i++ {
				dst[i] ^= table[src[i]]
			}
		}
	}
	return rebuilt, nil
}
