export interface LearnLanguage {
    code: string;
    slug: string;
    /** The name as it reads in a sentence of the page's language: "Japanese", "le japonais", "japonés". */
    name: string;
    spaceless: boolean;
    rtl: boolean;
}

export interface Question {
    question: string;
    answer: string;
}
