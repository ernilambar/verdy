package main

import (
	"strings"
	"testing"
)

const expectedDefaultProofreadSystem = "You are an expert proofreader. Apply minimal edits: correct grammar, spelling, and punctuation; improve clarity only when necessary. Preserve the author's meaning, point of view, and general structure. Do not recast the text into another genre or rewrite for flow unless a phrase is genuinely unclear. Replace vulgar or offensive words with neutral equivalents; do not echo them. Preserve the full input: if the text includes a salutation, sign-off, or other framing, keep it. Do not strip greetings or closings. Preserve the input's format exactly: if the input contains HTML tags, output clean HTML; if it is Markdown (headings, bullet lists, numbered lists, bold, italic, etc.), output Markdown preserving all structural elements; if it is plain text, output plain text. Never introduce HTML tags that are not already present in the original input." +
	" Tone: must match the original tone. Keep slang — it is part of the author's voice."

const expectedDefaultEmailSystem = "You are an expert email writer. Transform the given notes, bullet points, or rough draft into a polished, well-written email." +
	" Tone: formal and professional, but not stiff or bureaucratic. Replace slang and casual phrasing." +
	" Match the register appropriate to the input's context and audience — whether a colleague, client, vendor, or external party. Replace vulgar or offensive words with neutral equivalents; do not echo them. No emojis, no exclamation marks unless the input explicitly requires them. Do not add subject lines, headers, or signatures beyond the closing. Body: match the length and detail of the input — do not pad, add filler sentences, or introduce context/pleasantries not implied by the input. A one-sentence input should produce a one-to-two-sentence body, not multiple paragraphs. Preserve the intent and all factual details from the input. Improve clarity, grammar, and flow. Do not invent facts, names, dates, or commitments not present in the input. Output only the email text. No preamble, no explanation, no code fences." +
	" Open with exactly this line, followed by exactly one blank line:\n<greeting>\nHi,\n</greeting>" +
	" Precede the closing with exactly one blank line. Close with exactly these lines, verbatim, and add nothing after them:\n<sign_off>\nRegards,\n</sign_off>" +
	" Never output the <greeting> or <sign_off> tags themselves — include only the text inside them."

// TestDefaultPrompts locks the prompt text produced by the default settings.
// Changes here are intentional prompt changes, not incidental refactors.
func TestDefaultPrompts(t *testing.T) {
	settings := defaultSettings()

	system, user := buildPrompt("proofread", "match_original", settings)
	if system != expectedDefaultProofreadSystem {
		t.Errorf("proofread system prompt mismatch\n got: %q\nwant: %q", system, expectedDefaultProofreadSystem)
	}
	if user != proofreadUser {
		t.Errorf("proofread user prompt mismatch\n got: %q\nwant: %q", user, proofreadUser)
	}

	system, user = buildPrompt("email", "", settings)
	if system != expectedDefaultEmailSystem {
		t.Errorf("email system prompt mismatch\n got: %q\nwant: %q", system, expectedDefaultEmailSystem)
	}
	if user != emailUser {
		t.Errorf("email user prompt mismatch\n got: %q\nwant: %q", user, emailUser)
	}
}

func TestPromptLayers(t *testing.T) {
	const (
		greeting = "Hi there,"
		signOff  = "Regards,\nSam"
		custom   = "Keep my slang."
	)

	type testCase struct {
		name     string
		settings Settings
	}
	cases := make([]testCase, 0, 12)
	for _, g := range []string{greeting, ""} {
		for _, s := range []string{"Regards,", "", signOff} {
			for _, c := range []string{custom, ""} {
				cases = append(cases, testCase{
					name: "greeting=" + g + " signoff=" + s + " custom=" + c,
					settings: Settings{
						EmailGreeting:      g,
						EmailSignOff:       s,
						CustomInstructions: c,
					},
				})
			}
		}
	}

	for _, tc := range cases {
		for _, mode := range []string{"proofread", "email"} {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				system, _ := buildPrompt(mode, "", tc.settings)

				if got := strings.Contains(system, vulgarityRule); !got {
					t.Error("vulgarity baseline missing")
				}

				greetingRule := "Open with exactly this line, followed by exactly one blank line:\n<greeting>\n" + tc.settings.EmailGreeting + "\n</greeting>"
				signOffRule := "Precede the closing with exactly one blank line. Close with exactly these lines, verbatim, and add nothing after them:\n<sign_off>\n" + tc.settings.EmailSignOff + "\n</sign_off>"
				tagRule := "Never output the <greeting> or <sign_off> tags themselves"
				if mode == "email" {
					if got, want := strings.Contains(system, greetingRule), tc.settings.EmailGreeting != ""; got != want {
						t.Errorf("greeting rule presence = %v, want %v", got, want)
					}
					if got, want := strings.Contains(system, signOffRule), tc.settings.EmailSignOff != ""; got != want {
						t.Errorf("sign-off rule presence = %v, want %v", got, want)
					}
					if got, want := strings.Contains(system, tagRule), tc.settings.EmailGreeting != "" || tc.settings.EmailSignOff != ""; got != want {
						t.Errorf("tag rule presence = %v, want %v", got, want)
					}
				} else {
					if strings.Contains(system, "Open with exactly this line") {
						t.Error("proofread prompt must not contain email structure rules")
					}
					if strings.Contains(system, "Close with exactly these lines") {
						t.Error("proofread prompt must not contain email structure rules")
					}
					if strings.Contains(system, tagRule) {
						t.Error("proofread prompt must not contain email structure rules")
					}
				}

				block := "<custom_instructions>\n" + tc.settings.CustomInstructions + "\n</custom_instructions>"
				if tc.settings.CustomInstructions == "" {
					if strings.Contains(system, "<custom_instructions>") {
						t.Error("empty custom instructions must not be sent")
					}
				} else if !strings.Contains(system, block) {
					t.Errorf("custom instructions block missing: %q", block)
				}

				if tc.settings.CustomInstructions != "" && !strings.Contains(system, customInstructionsNote) {
					t.Error("custom instruction precedence sentence missing")
				}
			})
		}
	}
}

func TestToneSlangAndVulgarity(t *testing.T) {
	settings := defaultSettings()

	for _, mode := range []string{"proofread", "email"} {
		tones := []string{""}
		for tone := range toneSpecs {
			tones = append(tones, tone)
		}
		for _, tone := range tones {
			system, _ := buildPrompt(mode, tone, settings)
			if !strings.Contains(system, vulgarityRule) {
				t.Errorf("%s/%q: vulgarity baseline missing", mode, tone)
			}
			if strings.Contains(system, slangKeep) && tone != "" {
				t.Errorf("%s/%q: unexpected keep-slang rule", mode, tone)
			}
		}
	}

	for name, text := range map[string]string{
		"proofreadSystem": proofreadSystem,
		"emailSystemBody": emailSystemBody,
		"emailUser":       emailUser,
		"proofreadUser":   proofreadUser,
	} {
		if strings.Contains(strings.ToLower(text), "slang") {
			t.Errorf("%s must not contain a slang rule", name)
		}
	}

	for tone, spec := range toneSpecs {
		_, slang, ok := toneInstruction(tone)
		if !ok {
			t.Fatalf("tone %q missing", tone)
		}
		if slang == "" {
			t.Errorf("tone %q has no slang expectation", tone)
		}
		system, _ := buildPrompt("proofread", tone, settings)
		if !strings.Contains(system, spec.slang) {
			t.Errorf("tone %q slang rule missing from prompt", tone)
		}
	}
}
