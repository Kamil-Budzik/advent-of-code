
const char rollOfPaper = '@';

var grid = new List<char[]>();
(int row, int col)[] directions = [(0, 1), (0, -1), (1, 0), (-1, 0), (1, 1), (1, -1), (-1, 1), (-1, -1)];
var total = 0;

foreach (var line in File.ReadLines("./day4.txt"))
{
    grid.Add(line.ToCharArray());
}


// PART 1
for (var row = 0; row < grid.Count; row++)
{
    for (var col = 0; col < grid[0].Length; col++)
    {
        if (grid[row][col] == '.') continue;


        var adjacentElements = countAdjacentElements(row, col);
        if (adjacentElements < 4)
        {
            total++;
        }

    }
}


int countAdjacentElements(int row, int col)
{

    var adjacentElements = 0;
    foreach (var dir in directions)
    {
        int newRow = row + dir.row;
        int newCol = col + dir.col;

        if (newRow < 0 || newCol < 0 || newRow >= grid[0].Length || newCol >= grid.Count) continue;

        if (grid[newRow][newCol] == rollOfPaper)
        {
            adjacentElements++;
        }
    }

    return adjacentElements;

}
