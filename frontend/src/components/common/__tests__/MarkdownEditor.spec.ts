import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MarkdownEditor from '../MarkdownEditor.vue'

describe('MarkdownEditor', () => {
  it('formats the selected text through the toolbar', async () => {
    const wrapper = mount(MarkdownEditor, {
      props: {
        modelValue: 'Release details',
        editLabel: 'Edit',
        previewLabel: 'Preview',
      },
    })
    const textarea = wrapper.get('textarea').element as HTMLTextAreaElement
    textarea.setSelectionRange(0, 7)

    await wrapper.get('[aria-label="Bold"]').trigger('click')

    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual(['**Release** details'])
  })

  it('renders sanitized Markdown in preview mode', async () => {
    const wrapper = mount(MarkdownEditor, {
      props: {
        modelValue: '## Release\n\n<script>window.__xss = true</script>\n\n**safe**',
        editLabel: 'Edit',
        previewLabel: 'Preview',
      },
    })

    await wrapper.get('[role="tab"][aria-selected="false"]').trigger('click')

    expect(wrapper.get('.markdown-editor-preview h2').text()).toBe('Release')
    expect(wrapper.get('.markdown-editor-preview strong').text()).toBe('safe')
    expect(wrapper.find('.markdown-editor-preview script').exists()).toBe(false)
  })

  it('keeps form validation attributes on the editing textarea', () => {
    const wrapper = mount(MarkdownEditor, {
      props: {
        modelValue: '',
        id: 'release-content',
        required: true,
        maxLength: 20000,
      },
    })

    expect(wrapper.get('textarea').attributes()).toMatchObject({
      id: 'release-content',
      required: '',
      maxlength: '20000',
    })
  })
})
