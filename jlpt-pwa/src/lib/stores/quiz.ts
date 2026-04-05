import { writable } from 'svelte/store';

interface Question {
	id: string;
	stem: string;
	options: { text: string; index: number }[];
	type: string;
	jlpt_level: number;
}

interface QuizSession {
	currentQuestion: Question | null;
	answerResult: {
		is_correct: boolean;
		correct_answer: string;
		answer_id: string;
	} | null;
	isLoading: boolean;
}

function createQuizStore() {
	const { subscribe, set, update } = writable<QuizSession>({
		currentQuestion: null,
		answerResult: null,
		isLoading: false
	});

	return {
		subscribe,
		setQuestion: (question: Question) => update(s => ({ ...s, currentQuestion: question, answerResult: null })),
		setResult: (result: QuizSession['answerResult']) => update(s => ({ ...s, answerResult: result })),
		setLoading: (loading: boolean) => update(s => ({ ...s, isLoading: loading })),
		reset: () => set({ currentQuestion: null, answerResult: null, isLoading: false })
	};
}

export const quizSession = createQuizStore();
