import { render, screen, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { AuthorPage } from './AuthorPage'
import { sampleStudy } from './fixtures'

afterEach(() => sessionStorage.clear())
it('建课可增删题目，核对后才提交', () => {
  const send = vi.fn()
  render(
    <MemoryRouter>
      <AuthorPage data={sampleStudy()} busy={false} send={send} />
    </MemoryRouter>,
  )
  fireEvent.change(screen.getByLabelText('课程标题'), {
    target: { value: '配送员培训' },
  })
  fireEvent.change(screen.getByLabelText('实验模板'), {
    target: { value: 'route' },
  })
  fireEvent.click(screen.getByText('再加一道变式题'))
  expect(screen.getAllByLabelText('题干')).toHaveLength(2)
  fireEvent.click(screen.getAllByText('移除此题')[1])
  expect(screen.getByText('发布课程')).toBeDisabled()
  fireEvent.click(screen.getByLabelText(/已核对/))
  fireEvent.click(screen.getByText('发布课程'))
  expect(send).toHaveBeenCalledWith(
    {
      action: 'publish',
      draft: expect.objectContaining({
        title: '配送员培训',
        template: 'route',
      }),
    },
    expect.any(String),
  )
})
