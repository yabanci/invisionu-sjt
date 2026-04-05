import { render, screen, fireEvent } from '@testing-library/react';
import { EssayCard } from './EssayCard';
import type { EssayQuestion } from '@/lib/api';

const mockQuestion: EssayQuestion = {
  id: 'eq1',
  number: 1,
  body: 'Describe a time you overcame a challenge.',
  dimension: 5,
};

describe('EssayCard', () => {
  const onChange = jest.fn();

  beforeEach(() => {
    onChange.mockClear();
  });

  it('renders question body', () => {
    render(<EssayCard question={mockQuestion} value="" onChange={onChange} current={1} total={3} />);
    expect(screen.getByText('Describe a time you overcame a challenge.')).toBeInTheDocument();
  });

  it('renders textarea', () => {
    render(<EssayCard question={mockQuestion} value="" onChange={onChange} current={1} total={3} />);
    expect(screen.getByPlaceholderText('Share your thoughts, experiences, and reasoning...')).toBeInTheDocument();
  });

  it('shows word count 0 when empty', () => {
    render(<EssayCard question={mockQuestion} value="" onChange={onChange} current={1} total={3} />);
    expect(screen.getByText('0 words')).toBeInTheDocument();
  });

  it('updates word count as text changes', () => {
    const { rerender } = render(
      <EssayCard question={mockQuestion} value="hello world foo" onChange={onChange} current={1} total={3} />,
    );
    expect(screen.getByText('3 words')).toBeInTheDocument();

    rerender(
      <EssayCard question={mockQuestion} value="one two three four five" onChange={onChange} current={1} total={3} />,
    );
    expect(screen.getByText('5 words')).toBeInTheDocument();
  });

  it('shows Essay X/Y label', () => {
    render(<EssayCard question={mockQuestion} value="" onChange={onChange} current={2} total={5} />);
    expect(screen.getByText('Essay 2/5')).toBeInTheDocument();
  });

  it('calls onChange when textarea value changes', () => {
    render(<EssayCard question={mockQuestion} value="" onChange={onChange} current={1} total={3} />);
    const textarea = screen.getByPlaceholderText('Share your thoughts, experiences, and reasoning...');
    fireEvent.change(textarea, { target: { value: 'my response' } });
    expect(onChange).toHaveBeenCalledWith('my response');
  });
});
