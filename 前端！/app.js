const input = document.querySelector('#todo-input');
const addBtn = document.querySelector('#add-btn');
const list = document.querySelector('#todo-list');

let todos = [];

function addTodo() {
    let text = input.value.trim();
    if (!text) return;

    fetch('http://localhost:8080/todos', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text: text})
    })
    .then(res => res.json())
    .then(newTodo => {
        todos.push(newTodo);
        render();
    });
    input.value = '';
}

addBtn.addEventListener('click',addTodo);

input.addEventListener('keyup', function(e) {
    if (e.key === 'Enter') {
        addTodo();
    }
})

function render() {
    let htmlStr = '';
    for (let i=0;i<todos.length;i++) {
        htmlStr = htmlStr + '<li>' + todos[i].text + 
        '<button class="edit-btn" data-id="'+ todos[i].id +'">编辑</button>'+
        '<button class="del-btn" data-id="'+ todos[i].id +'">删除</button></li>';
    }
    list.innerHTML = htmlStr;
}

list.addEventListener('click',function(e) {
    if (e.target.className === 'del-btn') {
        let id = Number(e.target.getAttribute('data-id'));

        fetch('http://localhost:8080/todos/' + id, { method:'DELETE' })
        .then(() => {
            todos = todos.filter(t => t.id !== id);
            render();
        })
        // let index = e.target.getAttribute('data-index');
        // index = Number(index);
        // todos.splice(index,1);
        // render();
    }
    else if (e.target.className === 'edit-btn') {
        let id = Number(e.target.getAttribute('data-id'));
        let newText = prompt('请输入修改内容：');
        if (!newText) return;
        fetch('http://localhost:8080/todos/' + id, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ text: newText})
        })
        .then(res => res.json())
        .then(updated => {
            let t = todos.find(t => t.id === id);
            t.text = updated.text;
            render();
        })
        
    }
})

const p = fetch('http://localhost:8080/todos');
p.then(res => res.json()).then(data => {
    todos = data;
    render();
});