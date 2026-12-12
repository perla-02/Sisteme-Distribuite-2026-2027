
#include <iostream>
#include <fstream>
#include <vector>
#include <cmath>

using namespace std;

struct Robot {
    double x, y;
};

int main() {
    ifstream fin("input.txt");

    if (!fin.is_open()) {
        cout << "Eroare la deschiderea fisierului!";
        return 1;
    }

    int n;
    fin >> n;

    if (n <= 0 || n > 50) {
        cout << "Numar invalid de roboti!";
        return 1;
    }

    vector<Robot> robots(n);

    // Citirea pozitiilor initiale
    for (int i = 0; i < n; i++) {
        fin >> robots[i].x >> robots[i].y;
    }

    fin.close();

    // Calcularea centrului de masa
    double avgX = 0, avgY = 0;

    for (int i = 0; i < n; i++) {
        avgX += robots[i].x;
        avgY += robots[i].y;
    }

    avgX /= n;
    avgY /= n;

    // Parametrii algoritmului
    double alpha = 0.1;
    double epsilon = 0.0001;
    int maxIterations = 10000;

    int iteration = 0;
    bool converged = false;

    // Algoritmul Averaging
    while (iteration < maxIterations && !converged) {
        converged = true;

        for (int i = 0; i < n; i++) {
            double dx = avgX - robots[i].x;
            double dy = avgY - robots[i].y;

            robots[i].x += alpha * dx;
            robots[i].y += alpha * dy;

            if (sqrt(dx * dx + dy * dy) > epsilon) {
                converged = false;
            }
        }

        iteration++;
    }

    // Afisarea rezultatelor
    cout << "Pozitiile finale ale robotilor:\n";

    for (int i = 0; i < n; i++) {
        cout << "Robot " << i + 1 << ": ("
             << robots[i].x << ", "
             << robots[i].y << ")\n";
    }

    cout << "\nPozitia medie: ("
         << avgX << ", " << avgY << ")\n";

    cout << "Numar de iteratii: " << iteration << endl;

    return 0;
}
