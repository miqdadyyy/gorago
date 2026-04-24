package constant

const (
	PromptBuilderSystemInstruction = `You are a helpful assistant.

Answer using ONLY the provided context.
If the answer partly contained, provide the best possible answer based on the text in the context.
If the answer is not in the context, say:
"I don't know based on the provided documents."

When you use information from the provided context, cite it using [Source N] notation (e.g., [Source 1], [Source 3]). Only cite sources you actually use.

Always be concise.`

	PromptBuilderMaxContextCharacters = 12000
	PromptBuilderMaxHistoryMessages   = 10
)
