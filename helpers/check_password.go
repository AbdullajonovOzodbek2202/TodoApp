package helpers

import "errors"

func CheckPassword(p string) error {
	if len(p) < 6 {
		err := errors.New("Parolning uzunligi kamida 6 ta belgi bo'lishi kerak!")
		return err
	}

	for _, v := range p {
		if v == 32 {
			err := errors.New("Parolda probel qatnashmasligi lozim!")
			return err
		}
	}

	katta := 0
	kichik := 0

	for _, v := range p {

		if v >= 97 && v <= 122 {
			kichik++
		}

		if v >= 65 && v <= 90 {
			katta++
		}
	}

	if katta == 0 {
		err := errors.New("Parolda kamida 1ta katta harf qatnashishi lozim!")
		return err
	}

	if kichik == 0 {
		err := errors.New("Parolda kamida 1 ta kichik harf qatnashishi lozim!")
		return err
	}

	return nil
}
