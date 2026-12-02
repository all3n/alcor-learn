package english1000h_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/all3n/alcor-learn/server/internal/modules/english1000h"
)

func TestTransformLessonMarkdownPhoneticsAudioTablesAndImages(t *testing.T) {
	raw := `# 3.1.1. <span class="pho">ə</span>/<span class="pho">ɚ</span>

在 6 个基础元音中，<span class="pho">ə</span> 很重要。

![vowels-mouth-shape-ə](/images/vowels-mouth-shape-ə.svg)

<table>
<tbody>
<tr>
<td colspan="2"><strong>British</strong></td>
<td colspan="2"><strong>American</strong></td>
</tr>
<tr>
<td><span class="pho">ə</span><span class="speak-word-inline" data-audio-us-male="/audios/about-us-male.mp3" data-audio-uk-female="/audios/about-uk-female.mp3"></span></td>
<td><b>a</b>bout <span class="pho alt">əˈbaʊt</span></td>
<td><span class="pho">ɚ</span></td>
<td>work<b>er</b></td>
</tr>
</tbody>
</table>

<script>alert(1)</script>
`
	title := english1000h.ExtractMarkdownTitle("1000-hours/sounds-of-american-english/3.1.1-ə.md", raw)
	assert.Equal(t, "3.1.1. ə/ɚ", title)

	md, audios, images := english1000h.TransformLessonMarkdown("1000-hours/sounds-of-american-english/3.1.1-ə.md", raw)
	assert.Contains(t, md, "`⟦ə⟧`")
	assert.Contains(t, md, "`⟦əˈbaʊt⟧`")
	assert.Contains(t, md, "![vowels-mouth-shape-ə](alcor-img://1000-hours/public/images/vowels-mouth-shape-ə.svg)")
	assert.Contains(t, md, "[🔊 美男](alcor-audio://1000-hours/public/audios/about-us-male.mp3)")
	assert.Contains(t, md, "[🔊 英女](alcor-audio://1000-hours/public/audios/about-uk-female.mp3)")
	assert.Contains(t, md, "| **British** |  | **American** |  |")
	assert.Contains(t, md, "| --- | --- | --- | --- |")
	assert.NotContains(t, md, "<table>")

	require.Len(t, audios, 2)
	assert.Equal(t, "us_male", audios[0].Accent)
	assert.Equal(t, "1000-hours/public/audios/about-us-male.mp3", audios[0].AssetPath)
	require.Equal(t, []string{"1000-hours/public/images/vowels-mouth-shape-ə.svg"}, images)
}
