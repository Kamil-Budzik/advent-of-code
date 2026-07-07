
var lines = File.ReadAllLines("./day6.txt");
var lastLine = lines[^1];

var operatorPositions = new List<int>();

for (var i = 0; i < lastLine.Length; i++)
{
    var curr = lastLine[i];
    if (curr == '+' || curr == '*')
    {
        operatorPositions.Add(i);
    }
}



// Create empty hashmap <colPositon, numbers>
var problems = new Dictionary<int, List<int>>();
for (var i = 0; i < operatorPositions.Count; i++)
{
    problems[i] = new List<int>();
}



var numberLines = lines[..^1];


foreach (var line in numberLines)
{
    for (var i = 0; i < operatorPositions.Count - 1; i++)
    {
        var start = operatorPositions[i];
        var end = operatorPositions[i + 1];
        var curr = line[start..end].Trim();
        problems[i].Add(int.Parse(curr));
    }
    // last column added separately (doesnt have i + 1);
    var lastIndex = operatorPositions[^1];
    var last = line[lastIndex..].Trim();

    problems[operatorPositions.Count - 1].Add(int.Parse(last));
}


long total = 0;

for (var i = 0; i < problems.Count; i++)
{
    var op = lastLine[operatorPositions[i]];
    var numbers = problems[i];

    long result = op == '*' ? 1 : 0;

    foreach (var num in numbers)
    {
        if (op == '*') result *= num;
        else result += num;
    }

    total += result;
}

Console.WriteLine("Part 1: " + total);
