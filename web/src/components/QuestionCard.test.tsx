import { render, screen, fireEvent } from '@testing-library/react';
import { QuestionCard } from './QuestionCard';
import type { Question } from '@/lib/api';

const mockQuestion: Question = {
  id: 'q1',
  number: 1,
  technique: 'Behavioral',
  dimension: 3,
  body: 'You witness a teammate struggling with their workload.',
  options: [
    { label: 'A', text: 'Offer to help directly' },
    { label: 'B', text: 'Notify the manager' },
    { label: 'C', text: 'Wait and see' },
    { label: 'D', text: 'Suggest they prioritize' },
  ],
};

describe('QuestionCard', () => {
  const onChange = jest.fn();

  beforeEach(() => {
    onChange.mockClear();
  });

  it('renders question body text', () => {
    render(<QuestionCard question={mockQuestion} rankings={{}} onChange={onChange} total={10} />);
    expect(screen.getByText('You witness a teammate struggling with their workload.')).toBeInTheDocument();
  });

  it('renders all 4 options with labels', () => {
    render(<QuestionCard question={mockQuestion} rankings={{}} onChange={onChange} total={10} />);
    expect(screen.getByText('A')).toBeInTheDocument();
    expect(screen.getByText('B')).toBeInTheDocument();
    expect(screen.getByText('C')).toBeInTheDocument();
    expect(screen.getByText('D')).toBeInTheDocument();
    expect(screen.getByText('Offer to help directly')).toBeInTheDocument();
    expect(screen.getByText('Notify the manager')).toBeInTheDocument();
    expect(screen.getByText('Wait and see')).toBeInTheDocument();
    expect(screen.getByText('Suggest they prioritize')).toBeInTheDocument();
  });

  it('renders rank buttons for each option', () => {
    render(<QuestionCard question={mockQuestion} rankings={{}} onChange={onChange} total={10} />);
    const buttons = screen.getAllByRole('button');
    // 4 options x 4 rank buttons = 16
    expect(buttons).toHaveLength(16);
    expect(screen.getAllByText('①')).toHaveLength(4);
    expect(screen.getAllByText('②')).toHaveLength(4);
    expect(screen.getAllByText('③')).toHaveLength(4);
    expect(screen.getAllByText('④')).toHaveLength(4);
  });

  it('shows dimension badge', () => {
    render(<QuestionCard question={mockQuestion} rankings={{}} onChange={onChange} total={10} />);
    expect(screen.getByText('Dim 3')).toBeInTheDocument();
  });

  it('shows technique badge', () => {
    render(<QuestionCard question={mockQuestion} rankings={{}} onChange={onChange} total={10} />);
    expect(screen.getByText('Behavioral')).toBeInTheDocument();
  });

  it('calls onChange when rank button clicked', () => {
    render(<QuestionCard question={mockQuestion} rankings={{}} onChange={onChange} total={10} />);
    const firstRankButtons = screen.getAllByText('①');
    fireEvent.click(firstRankButtons[0]);
    expect(onChange).toHaveBeenCalledWith('A', 1);
  });

  it('highlights selected rank button', () => {
    render(<QuestionCard question={mockQuestion} rankings={{ A: 2 }} onChange={onChange} total={10} />);
    const secondRankButtons = screen.getAllByText('②');
    // The first ② button (option A) should have the selected class
    expect(secondRankButtons[0].className).toContain('bg-brand-800');
  });
});
