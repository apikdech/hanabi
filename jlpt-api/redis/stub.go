// Redis package stub for compilation
package redis

import (
	"context"
)

// Client represents a Redis client
type Client struct{}

// Z represents a sorted set member
type Z struct {
	Score  float64
	Member interface{}
}

// ZRangeWithScoresCmd represents the result of ZRangeWithScores
type ZRangeWithScoresCmd struct {
	Val []Z
	Err error
}

// Result returns the sorted set members with scores
func (cmd *ZRangeWithScoresCmd) Result() ([]Z, error) {
	return cmd.Val, cmd.Err
}

// ZRangeWithScores returns a range of members with scores from a sorted set
func (c *Client) ZRangeWithScores(ctx context.Context, key string, start, stop int64) *ZRangeWithScoresCmd {
	return &ZRangeWithScoresCmd{Val: []Z{}, Err: nil}
}

// ZRevRangeWithScoresCmd represents the result of ZRevRangeWithScores
type ZRevRangeWithScoresCmd struct {
	Val []Z
	Err error
}

// Result returns the sorted set members with scores
func (cmd *ZRevRangeWithScoresCmd) Result() ([]Z, error) {
	return cmd.Val, cmd.Err
}

// ZRevRangeWithScores returns a range of members with scores from a sorted set, ordered from high to low
func (c *Client) ZRevRangeWithScores(ctx context.Context, key string, start, stop int64) *ZRevRangeWithScoresCmd {
	return &ZRevRangeWithScoresCmd{Val: []Z{}, Err: nil}
}

// ZScoreCmd represents the result of ZScore
type ZScoreCmd struct {
	Val float64
	Err error
}

// Result returns the score
func (cmd *ZScoreCmd) Result() (float64, error) {
	return cmd.Val, cmd.Err
}

// ZScore returns the score of a member in a sorted set
func (c *Client) ZScore(ctx context.Context, key, member string) *ZScoreCmd {
	return &ZScoreCmd{Val: 0, Err: nil}
}

// ZAddCmd represents the result of ZAdd
type ZAddCmd struct {
	Val int64
	Err error
}

// ZAdd adds members with scores to a sorted set
func (c *Client) ZAdd(ctx context.Context, key string, members ...Z) *ZAddCmd {
	return &ZAddCmd{Val: int64(len(members)), Err: nil}
}
