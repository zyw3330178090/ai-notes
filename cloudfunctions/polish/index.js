const cloud = require('wx-server-sdk')
cloud.init({ env: cloud.DYNAMIC_CURRENT_ENV })

exports.main = async (event, context) => {
  try {
    const { content, prompt } = event
    
    // 调用OpenAI API
    const response = await cloud.openapi.ai.polish({
      messages: [
        {
          role: 'system',
          content: '你是一个专业的文本润色助手。直接返回润色后的内容，不要包含任何其他提示词或说明。'
        },
        {
          role: 'user',
          content: `${prompt || '请润色以下内容，使其更加优雅、专业和流畅，但保持原文的主要意思。直接返回润色后的内容，不要包含任何其他不相关的话。比如‘润色后的内容如下’‘如果有其他需要’等等这些。'}\n\n${content}`
        }
      ],
      temperature: 0.7,
      max_tokens: 2000
    })

    // 直接返回AI的回复内容
    return {
      content: response.choices[0].message.content.trim()
    }
  } catch (error) {
    console.error(error)
    throw new Error('润色失败：' + error.message)
  }
} 