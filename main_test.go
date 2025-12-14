package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {

	result := generateRandomElements(0)
	assert.Nil(t, result, "expected nil when size is 0")

	size := 100
	result = generateRandomElements(size)
	require.NotNil(t, result, "result should not be nil")
	assert.Equal(t, size, len(result), "length should match requested size")
}

func TestMaximum(t *testing.T) {
	s := []int{}
	result := maximum(s)
	assert.Equal(t, result, 0)

	s = nil
	result = maximum(s)
	assert.Equal(t, result, 0)

	s = []int{12, 45, 65, 3, 158, 1024, 43, 54}
	result = maximum(s)
	assert.Equal(t, result, 1024)
}

func TestMaxChunks(t *testing.T) {
	s := []int{}
	result := maximum(s)
	assert.Equal(t, result, 0)

	s = nil
	result = maximum(s)
	assert.Equal(t, result, 0)

	s = []int{162960, 726682, 1017286, 1646775, 825632, 1434353, 1585563, 953755, 53026, 633281,
		909937, 1133065, 33036, 551148, 1220558, 327332, 412888, 783733, 536091, 871368, 260799,
		35995, 829022, 587015, 1107361, 415245, 1193533, 780279, 1502895, 1654395, 1092794, 98539,
		1543825, 1578328, 1661620, 1674587, 1069867, 1524629, 646148, 630954, 1279525, 777850, 58958,
		625593, 528320, 102353, 255296, 787606, 1372005, 303892, 542517, 784391, 1531752, 1435827,
		462382, 926151, 1555972, 277289, 383434, 1246361, 1366536, 1072911, 1095697, 751955, 1019733,
		911575, 1164578, 1158330, 81103, 1433182, 1207945, 443919, 607959, 281913, 1030682, 368014,
		766930, 595087, 395845, 1267368, 940596, 1227434, 1376028, 662018, 1629122, 1667237, 1187015,
		677300, 625882, 1439562, 1616268, 270052, 1225754, 1272863, 411865, 683618, 1464737, 1589178,
		592951, 1102945}

	result = maxChunks(s)
	assert.Equal(t, result, 1674587)
}
