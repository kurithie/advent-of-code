#!/usr/bin/env dotnet

Console.WriteLine(File.ReadAllLines("input.txt")
    .CountBy(x => x)
    .OrderByDescending(x => x.Value)
    .TakeLast(3)
    .Select(x => int.Parse(x.Key))
    .Aggregate(1, (x, y) => x * y));
