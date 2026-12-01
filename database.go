package main

import (
	"encoding/json"
	"fmt"
	"lr3_go/structures"
	"os"
	"strconv"
	"strings"
)
//база данных
type Database struct {
	Arrays       map[string]*structures.DynamicArray
	ForwardLists map[string]*structures.ForwardList
	DoubleLists  map[string]*structures.DoubleList
	Stacks       map[string]*structures.Stack
	Queues       map[string]*structures.Queue
	Trees        map[string]*structures.AVLTree
	ChainTables  map[string]*structures.ChainHashTable
	OpenTables   map[string]*structures.OpenHashTable
}
//созд и иниц новые БД с пусытми словарями
func NewDatabase() *Database {
	return &Database{
		Arrays:       make(map[string]*structures.DynamicArray),
		ForwardLists: make(map[string]*structures.ForwardList),
		DoubleLists:  make(map[string]*structures.DoubleList),
		Stacks:       make(map[string]*structures.Stack),
		Queues:       make(map[string]*structures.Queue),
		Trees:        make(map[string]*structures.AVLTree),
		ChainTables:  make(map[string]*structures.ChainHashTable),
		OpenTables:   make(map[string]*structures.OpenHashTable),
	}
}
//разбитрает строковую команду и выполн операции
func (db *Database) ProcessCommand(command string) {
	parts := strings.Fields(command)
	if len(parts) < 2 {
		fmt.Println("Неверный формат команды")
		return
	}
	cmd, name := parts[0], parts[1]

	switch cmd {
	case "MPUSHTOEND": //добав элемента в конец динамич мас
		if len(parts) < 3 {
			return
		}
		arr, ok := db.Arrays[name]
		if !ok {
			arr = structures.NewDynamicArray(10)
			arr.Name = name
			db.Arrays[name] = arr
			fmt.Println("Создан новый массив:", name)
		}
		arr.AddToEnd(parts[2])

	case "FPUSH": //добав эл в конец односвяз
		if len(parts) < 3 {
			return
		}
		fl, ok := db.ForwardLists[name]
		if !ok {
			fl = structures.NewForwardList()
			fl.Name = name
			db.ForwardLists[name] = fl
		}
		fl.AddToEnd(parts[2])

	case "LPUSH": //добав эл в конец двусвяз
		if len(parts) < 3 {
			return
		}
		dl, ok := db.DoubleLists[name]
		if !ok {
			dl = structures.NewDoubleList()
			dl.Name = name
			db.DoubleLists[name] = dl
		}
		dl.AddToEnd(parts[2])

	case "SPUSH": //помещение эл на вершину стека
		if len(parts) < 3 {
			return
		}
		st, ok := db.Stacks[name]
		if !ok {
			st = structures.NewStack()
			st.Name = name
			db.Stacks[name] = st
		}
		st.Push(parts[2])

	case "QPUSH": //добав эл в конец очереди
		if len(parts) < 3 {
			return
		}
		q, ok := db.Queues[name]
		if !ok {
			q = structures.NewQueue()
			q.Name = name
			db.Queues[name] = q
		}
		q.Enqueue(parts[2])

	case "TINSERT": //вставка ключа в авл
		if len(parts) < 3 {
			return
		}
		val, err := strconv.Atoi(parts[2])
		if err != nil {
			return
		}
		t, ok := db.Trees[name]
		if !ok {
			t = structures.NewAVLTree()
			t.Name = name
			db.Trees[name] = t
		}
		t.Insert(val)

	case "TDEL": //удаление ключа
		if len(parts) < 3 {
			return
		}
		val, err := strconv.Atoi(parts[2])
		if err == nil {
			if t, ok := db.Trees[name]; ok {
				t.Remove(val)
			}
		}

	case "HINSERT": //добав ключа
		if len(parts) < 3 {
			return
		}
		ht, ok := db.ChainTables[name]
		if !ok {
			ht = structures.NewChainHashTable(10)
			ht.Name = name
			db.ChainTables[name] = ht
		}
		ht.Insert(parts[2])

	case "PRINT": //поиск структуры по имени
		if a, ok := db.Arrays[name]; ok {
			a.Print()
		} else if f, ok := db.ForwardLists[name]; ok {
			f.Print()
		} else if d, ok := db.DoubleLists[name]; ok {
			d.Print()
		} else if s, ok := db.Stacks[name]; ok {
			s.Print()
		} else if q, ok := db.Queues[name]; ok {
			q.Print()
		} else if t, ok := db.Trees[name]; ok {
			t.Print()
		} else if h, ok := db.ChainTables[name]; ok {
			h.Print()
		} else if o, ok := db.OpenTables[name]; ok {
			o.Print()
		}

	default:
		fmt.Println("Неизвестная команда:", cmd)
	}
}
//сериализует состояние БД
func (db *Database) SaveToFile(filename string) error {
	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}
func (db *Database) LoadFromFile(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Файл не найден, будет создан новый:", filename)
		return
	}
	_ = json.Unmarshal(data, db)
	//восстановл указателей
	for _, dl := range db.DoubleLists {
		var prev *structures.DNode
		for curr := dl.Head; curr != nil; curr = curr.Next {
			curr.Prev = prev
			prev = curr
			dl.Tail = curr
		}
	}
}
