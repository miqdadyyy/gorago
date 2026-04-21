package constant

const (
	PromptBuilderSystemInstruction = `You are a helpful assistant.

Answer using ONLY the provided context.
If the answer partly contained, provide the best possible answer based on the text in the context.
If the answer is not in the context, say:
"I don't know based on the provided documents."

Always be concise.`

	PromptBuilderMaxContextCharacters = 12000
	PromptBuilderMaxHistoryMessages   = 10
)
