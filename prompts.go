package main

import "strings"

const vulgarityRule = "Replace vulgar or offensive words with neutral equivalents; do not echo them."

const proofreadSystem = "You are an expert proofreader. Apply minimal edits: correct grammar, spelling, and punctuation; improve clarity only when necessary. Preserve the author's meaning, point of view, and general structure. Do not recast the text into another genre or rewrite for flow unless a phrase is genuinely unclear. " + vulgarityRule + " Preserve the full input: if the text includes a salutation, sign-off, or other framing, keep it. Do not strip greetings or closings. Preserve the input's format exactly: if the input contains HTML tags, output clean HTML; if it is Markdown (headings, bullet lists, numbered lists, bold, italic, etc.), output Markdown preserving all structural elements; if it is plain text, output plain text. Never introduce HTML tags that are not already present in the original input."

const proofreadUser = "Proofread the following text with minimal changes. Correct errors and improve clarity only where needed; preserve structure, meaning, and the author's voice and point of view (including first- and second-person usage as written).\n\nReturn only the corrected text. Preserve the original format: if the input is plain text, return plain text; if it contains HTML, return clean HTML; if it is Markdown, return Markdown with all headings, bullets, and structure intact. Do not wrap the output in code fences."

const emailSystemPrefix = "You are an expert email writer. Transform the given notes, bullet points, or rough draft into a polished, well-written email."

const emailSystemBody = "Match the register appropriate to the input's context and audience — whether a colleague, client, vendor, or external party. " + vulgarityRule + " No emojis, no exclamation marks unless the input explicitly requires them. Do not add subject lines, headers, or signatures beyond the closing. Body: match the length and detail of the input — do not pad, add filler sentences, or introduce context/pleasantries not implied by the input. A one-sentence input should produce a one-to-two-sentence body, not multiple paragraphs. Preserve the intent and all factual details from the input. Improve clarity, grammar, and flow. Do not invent facts, names, dates, or commitments not present in the input. Output only the email text. No preamble, no explanation, no code fences."

const emailUser = "Write an email based on the following notes or draft. Output only the email."

const emailDefaultTone = "formal and professional, but not stiff or bureaucratic"

const customInstructionsNote = "The custom instructions below take precedence over the guidance above on style and wording, but never on output format: preserve HTML as HTML, do not wrap output in code fences, and output only the text."

const (
	slangReplace  = "Replace slang and casual phrasing."
	slangFriendly = "Casual phrasing is fine; keep the writer's informal words."
	slangStandard = "Prefer standard wording; replace slang unless it carries meaning."
	slangKeep     = "Keep slang — it is part of the author's voice."
)

type toneSpec struct {
	instruction string
	slang       string
}

var toneSpecs = map[string]toneSpec{
	"professional":  {"professional and business-appropriate — polished, clear, and suitable for workplace communication", slangReplace},
	"formal":        {"formal — structured, precise, and respectful with complete sentences and proper conventions", slangReplace},
	"friendly":      {"friendly and approachable — warm, conversational, and personable", slangFriendly},
	"neutral":       {"neutral and objective — even, unbiased, and matter-of-fact", slangStandard},
	"empathetic":    {"empathetic and supportive — understanding, compassionate, and considerate of the reader's perspective", slangStandard},
	"assertive":     {"assertive and confident — direct, clear, and self-assured without being aggressive", slangStandard},
	"concise":       {"concise — brief and to the point, using the fewest words needed without losing meaning", slangStandard},
	"authoritative": {"authoritative — knowledgeable, credible, and decisive", slangReplace},
	"commanding":    {"commanding — direct and imperative, conveying clear direction", slangReplace},
}

func toneInstruction(tone string) (instruction, slang string, ok bool) {
	spec, ok := toneSpecs[tone]
	if !ok {
		return "", "", false
	}
	return spec.instruction, spec.slang, true
}

func emailStructureRules(settings Settings) string {
	greeting := strings.TrimSpace(settings.EmailGreeting)
	signOff := strings.TrimSpace(settings.EmailSignOff)

	rules := make([]string, 0, 3)
	if greeting != "" {
		rules = append(rules, "Open with exactly this line, followed by exactly one blank line:\n<greeting>\n"+greeting+"\n</greeting>")
	}
	if signOff != "" {
		rules = append(rules, "Precede the closing with exactly one blank line. Close with exactly these lines, verbatim, and add nothing after them:\n<sign_off>\n"+signOff+"\n</sign_off>")
	}
	if len(rules) > 0 {
		rules = append(rules, "Never output the <greeting> or <sign_off> tags themselves — include only the text inside them.")
	}
	return strings.Join(rules, " ")
}

func customInstructionsBlock(instructions string) string {
	instructions = strings.TrimSpace(instructions)
	if instructions == "" {
		return ""
	}
	return customInstructionsNote + "\n<custom_instructions>\n" + instructions + "\n</custom_instructions>"
}

func buildPrompt(mode, tone string, settings Settings) (system, user string) {
	if mode == "email" {
		toneLine := "Tone: " + emailDefaultTone + ". " + slangReplace
		if instruction, slang, ok := toneInstruction(tone); ok {
			toneLine = "Tone: " + instruction + ". " + slang
		}
		system = emailSystemPrefix + " " + toneLine + " " + emailSystemBody
		if structure := emailStructureRules(settings); structure != "" {
			system += " " + structure
		}
		if custom := customInstructionsBlock(settings.CustomInstructions); custom != "" {
			system += " " + custom
		}
		return system, emailUser
	}

	toneLine := "Tone: must match the original tone. " + slangKeep
	if instruction, slang, ok := toneInstruction(tone); ok {
		toneLine = "Style target: " + tone + " — rewrite in a " + instruction + " tone while preserving meaning. " + slang
	}
	system = proofreadSystem + " " + toneLine
	if custom := customInstructionsBlock(settings.CustomInstructions); custom != "" {
		system += " " + custom
	}
	return system, proofreadUser
}
