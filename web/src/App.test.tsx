import { render, screen } from '@testing-library/react'
import { App } from './App'

describe('App', () => {
  it('renders the project welcome message', () => {
    render(<App />)
    expect(
      screen.getByRole('heading', { name: '让学习形成回路' }),
    ).toBeInTheDocument()
  })
})
