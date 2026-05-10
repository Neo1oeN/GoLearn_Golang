const quizData = [
    {
        question: "How do you declare a variable in Go?",
        options: ["var x int", "int x", "variable x", "x := 5"],
        correct: 0 // For the sake of simplicity, multiple can be correct but we pick one
    },
    {
        question: "What is the only loop in Go?",
        options: ["while", "do-while", "for", "foreach"],
        correct: 2
    }
];

let currentQuestion = 0;

function loadQuestion() {
    const questionEl = document.getElementById('question');
    const optionsEl = document.getElementById('options');
    const feedbackEl = document.getElementById('feedback');

    if (!questionEl) return;

    feedbackEl.innerText = '';
    const q = quizData[currentQuestion];
    questionEl.innerText = q.question;
    optionsEl.innerHTML = '';

    q.options.forEach((opt, index) => {
        const btn = document.createElement('button');
        btn.innerText = opt;
        btn.className = 'option-btn';
        btn.onclick = () => checkAnswer(index);
        optionsEl.appendChild(btn);
    });
}

function checkAnswer(index) {
    const feedbackEl = document.getElementById('feedback');
    if (index === quizData[currentQuestion].correct) {
        feedbackEl.innerText = "Correct! 🎉";
        feedbackEl.style.color = "green";
        currentQuestion++;
        if (currentQuestion < quizData.length) {
            setTimeout(loadQuestion, 1500);
        } else {
            feedbackEl.innerText = "Congratulations! You finished the quiz! 🏆";
        }
    } else {
        feedbackEl.innerText = "Try again! ❌";
        feedbackEl.style.color = "red";
    }
}

document.addEventListener('DOMContentLoaded', loadQuestion);
