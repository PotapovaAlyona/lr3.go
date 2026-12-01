package structures

import "fmt"

type Stack struct {
	Name string
	Top  *Node
}

func NewStack() *Stack {
	return &Stack{}
}
//Push снимает и возвр верхний эл с вершины стека
func (s *Stack) Push(data string) {
	s.Top = &Node{Key: data, Next: s.Top}
}
//pop сниамет и возвр верхний эл 
//возвр ошбику елси путсо
func (s *Stack) Pop() (string, error) {
	if s.Top == nil {
		return "", fmt.Errorf("извлечение из пустого стека")
	}
	val := s.Top.Key
	s.Top = s.Top.Next
	return val, nil
}
//peek возвр знач эл на вершине стека без удаления
func (s *Stack) Peek() (string, error) {
	if s.Top == nil {
		return "", fmt.Errorf("стек пустой")
	}
	return s.Top.Key, nil
}

func (s *Stack) Print() {
	fmt.Printf("Стек %s (сверху вниз): ", s.Name)
	for curr := s.Top; curr != nil; curr = curr.Next {
		fmt.Printf("%s ", curr.Key)
	}
	fmt.Println()
}
