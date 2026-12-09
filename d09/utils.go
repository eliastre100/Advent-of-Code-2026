package main

func Map[T, U any](slice []T, f func(int, T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = f(i, v)
	}
	return result
}
