import { useState, useEffect, useMemo, useRef, useCallback } from 'react';
import { Card, Grid, Button, Tabs, LoadingOverlay, ActionIcon } from '@mantine/core';
import { IconTrendingUp, IconCalendar, IconChartPie, IconChartBar, IconZoomIn, IconZoomOut, IconRefresh } from '@tabler/icons-react';
import { GetMonthlyIncomeExpenseReport, GetCategoryIncomeExpenseReport, GetBudgetReport } from '../../generated/wailsjs/wailsjs/go/app/ReportService';

interface MonthlyData {
  month: string;
  income: string;
  expense: string;
  net: string;
}

interface CategoryData {
  categoryID: number;
  categoryName: string;
  amount: string;
  isIncome: boolean;
}

interface BudgetData {
  categoryID: number;
  categoryName: string;
  month: number;
  budget: string;
}

const COLORS = ['#6366f1', '#8b5cf6', '#a855f7', '#d946ef', '#ec4899', '#f43f5e', '#f97316', '#eab308'];

function Reports() {
  const [monthlyData, setMonthlyData] = useState<MonthlyData[]>([]);
  const [categoryData, setCategoryData] = useState<CategoryData[]>([]);
  const [budgetData, setBudgetData] = useState<BudgetData[]>([]);
  const [loading, setLoading] = useState(true);
  
  // Zoom and pan state
  const [zoom, setZoom] = useState(1);
  const [panOffset, setPanOffset] = useState(0);
  const [isDragging, setIsDragging] = useState(false);
  const [dragStart, setDragStart] = useState(0);
  const svgRef = useRef<SVGSVGElement>(null);

  useEffect(() => {
    const fetchData = async () => {
      setLoading(true);
      try {
        const [monthly, category, budget] = await Promise.all([
          GetMonthlyIncomeExpenseReport(),
          GetCategoryIncomeExpenseReport(),
          GetBudgetReport(),
        ]);
        setMonthlyData(monthly as MonthlyData[]);
        setCategoryData(category as CategoryData[]);
        setBudgetData(budget as BudgetData[]);
      } catch (error) {
        console.error('Failed to fetch report data:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, []);

  const sortedMonthlyData = [...monthlyData].sort((a, b) => a.month.localeCompare(b.month));
  
  const expenseCategories = categoryData.filter(c => !c.isIncome);
  
  const totalExpense = expenseCategories.reduce((sum, cat) => {
    const val = parseFloat(cat.amount.replace(/[^0-9.-]/g, ''));
    return sum + Math.abs(val);
  }, 0);

  const chartData = sortedMonthlyData.map(item => ({
    month: item.month,
    income: parseFloat(item.income.replace(/[^0-9.-]/g, '')) || 0,
    expense: Math.abs(parseFloat(item.expense.replace(/[^0-9.-]/g, ''))) || 0,
  }));

  // Chart dimensions
  const chartPadding = { top: 20, right: 30, bottom: 50, left: 60 };
  const chartWidth = 800;
  const chartHeight = 320;
  const innerW = chartWidth - chartPadding.left - chartPadding.right;
  const innerH = chartHeight - chartPadding.top - chartPadding.bottom;

  const { yMax, yMin } = useMemo(() => {
    let max = 0, min = 0;
    chartData.forEach(d => {
      if (d.income > max) max = d.income;
      if (d.expense > max) max = d.expense;
      if (d.income < min) min = d.income;
      if (d.expense < min) min = d.expense;
    });
    return { yMax: max, yMin: min };
  }, [chartData]);

  const yRange = Math.max(yMax - yMin, 1);
  const yTop = yMax > 0 ? (yMax / yRange) * innerH : 0;
  const yZero = innerH - yTop;
  const months = chartData.map(d => d.month);
  const baseXStep = months.length > 1 ? innerW / (months.length - 1) : innerW / 2;
  const xStep = baseXStep * zoom;

  // Calculate visible range based on panOffset and zoom
  const totalWidth = xStep * (months.length - 1);

  const xForIndex = (i: number) => chartPadding.left + i * xStep + panOffset;
  const yForVal = (v: number) => chartPadding.top + innerH - (v / yRange) * innerH;

  const incomePath = chartData.map((d, i) => `${i === 0 ? 'M' : 'L'} ${xForIndex(i)} ${yForVal(d.income)}`).join(' ');
  const expensePath = chartData.map((d, i) => `${i === 0 ? 'M' : 'L'} ${xForIndex(i)} ${yForVal(d.expense)}`).join(' ');

  // Filter visible points for rendering
  const visibleIndices = chartData.map((_, i) => i).filter(i => {
    const x = xForIndex(i);
    return x >= chartPadding.left - 50 && x <= chartWidth - chartPadding.right + 50;
  });

  // Zoom handlers
  const handleZoomIn = useCallback(() => {
    setZoom(prev => Math.min(prev * 1.3, 5));
  }, []);

  const handleZoomOut = useCallback(() => {
    setZoom(prev => Math.max(prev / 1.3, 0.5));
  }, []);

  const handleReset = useCallback(() => {
    setZoom(1);
    setPanOffset(0);
  }, []);

  // Mouse wheel zoom
  const handleWheel = useCallback((e: React.WheelEvent) => {
    e.preventDefault();
    const delta = e.deltaY > 0 ? 0.9 : 1.1;
    setZoom(prev => {
      const newZoom = Math.max(0.5, Math.min(5, prev * delta));
      // Adjust pan to zoom toward cursor position
      const mouseX = e.nativeEvent.offsetX - chartPadding.left;
      const mouseRatio = mouseX / innerW;
      const widthDiff = (newZoom - prev) * baseXStep * (months.length - 1);
      setPanOffset(prevPan => prevPan - widthDiff * mouseRatio);
      return newZoom;
    });
  }, [baseXStep, months.length, innerW, chartPadding.left]);

  // Pan handlers
  const handleMouseDown = useCallback((e: React.MouseEvent) => {
    if (e.button === 0) {
      setIsDragging(true);
      setDragStart(e.clientX - panOffset);
    }
  }, [panOffset]);

  const handleMouseMove = useCallback((e: React.MouseEvent) => {
    if (isDragging) {
      const newOffset = e.clientX - dragStart;
      // Limit panning
      const maxOffset = 100;
      const minOffset = -(totalWidth + 100);
      setPanOffset(Math.max(minOffset, Math.min(maxOffset, newOffset)));
    }
  }, [isDragging, dragStart, totalWidth]);

  const handleMouseUp = useCallback(() => {
    setIsDragging(false);
  }, []);

  // Hover tooltip
  const [hoverIdx, setHoverIdx] = useState<number | null>(null);

  // Find closest visible point to hover
  const getClosestIndex = useCallback((mouseX: number) => {
    let closest = 0;
    let minDist = Infinity;
    visibleIndices.forEach(i => {
      const x = xForIndex(i);
      const dist = Math.abs(x - mouseX);
      if (dist < minDist) {
        minDist = dist;
        closest = i;
      }
    });
    return closest;
  }, [visibleIndices, xForIndex]);

  const handleSvgMouseMove = useCallback((e: React.MouseEvent<SVGSVGElement>) => {
    if (isDragging) {
      handleMouseMove(e);
      return;
    }
    const rect = svgRef.current?.getBoundingClientRect();
    if (rect) {
      const mouseX = e.clientX - rect.left;
      const idx = getClosestIndex(mouseX);
      setHoverIdx(idx);
    }
  }, [isDragging, handleMouseMove, getClosestIndex]);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">Reports</h2>
          <p className="text-gray-400">Analyze your financial data</p>
        </div>
        <Button>
          <IconCalendar className="w-4 h-4 mr-2" />
          Select Date Range
        </Button>
      </div>

      <Tabs defaultValue="overview">
        <Tabs.List className="mb-6">
          <Tabs.Tab value="overview">
            <IconTrendingUp className="w-4 h-4 mr-2" />
            Overview
          </Tabs.Tab>
          <Tabs.Tab value="income-expense">
            <IconChartBar className="w-4 h-4 mr-2" />
            Income vs Expense
          </Tabs.Tab>
          <Tabs.Tab value="categories">
            <IconChartPie className="w-4 h-4 mr-2" />
            Categories
          </Tabs.Tab>
          <Tabs.Tab value="budget">
            <IconChartBar className="w-4 h-4 mr-2" />
            Budget
          </Tabs.Tab>
        </Tabs.List>

        <LoadingOverlay visible={loading} />

        <Tabs.Panel value="overview">
          <Grid gutter="md">
            <Grid.Col span={8}>
              <Card bg="dark.7" p="lg">
                <div className="flex items-center justify-between mb-4">
                  <h3 className="font-semibold">Income & Expense Trend</h3>
                  <div className="flex items-center gap-1">
                    <ActionIcon variant="subtle" size="sm" onClick={handleZoomOut} title="Zoom Out">
                      <IconZoomOut size={16} />
                    </ActionIcon>
                    <span className="text-xs text-gray-400 min-w-[40px] text-center">{Math.round(zoom * 100)}%</span>
                    <ActionIcon variant="subtle" size="sm" onClick={handleZoomIn} title="Zoom In">
                      <IconZoomIn size={16} />
                    </ActionIcon>
                    <ActionIcon variant="subtle" size="sm" onClick={handleReset} title="Reset View" className="ml-2">
                      <IconRefresh size={16} />
                    </ActionIcon>
                  </div>
                </div>
                {chartData.length > 0 ? (
                  <div 
                    style={{ overflow: 'hidden', cursor: isDragging ? 'grabbing' : 'grab' }}
                    onWheel={handleWheel}
                  >
                    <svg 
                      ref={svgRef}
                      width="100%" 
                      height={chartHeight} 
                      viewBox={`0 0 ${chartWidth} ${chartHeight}`}
                      onMouseDown={handleMouseDown}
                      onMouseMove={handleSvgMouseMove}
                      onMouseUp={handleMouseUp}
                      onMouseLeave={() => { handleMouseUp(); setHoverIdx(null); }}
                      style={{ userSelect: 'none' }}
                    >
                      <defs>
                        <clipPath id="chart-clip">
                          <rect x={chartPadding.left} y={chartPadding.top} width={innerW} height={innerH} />
                        </clipPath>
                      </defs>
                      
                      {/* Grid lines */}
                      {Array.from({ length: 5 }).map((_, i) => {
                        const y = chartPadding.top + (innerH / 4) * i;
                        const val = yMax - (yRange / 4) * i;
                        return (
                          <g key={i}>
                            <line x1={chartPadding.left} y1={y} x2={chartWidth - chartPadding.right} y2={y} stroke="#2d2d3d" strokeDasharray="3 3" />
                            <text x={chartPadding.left - 8} y={y + 4} textAnchor="end" fill="#71717a" fontSize="11">
                              {val >= 10000 ? `${(val / 10000).toFixed(1)}w` : val.toFixed(0)}
                            </text>
                          </g>
                        );
                      })}

                      {/* Zero line */}
                      {yZero >= chartPadding.top && yZero <= chartPadding.top + innerH && (
                        <line x1={chartPadding.left} y1={yZero} x2={chartWidth - chartPadding.right} y2={yZero} stroke="#52525b" strokeWidth={1} />
                      )}

                      {/* Chart content clipped to area */}
                      <g clipPath="url(#chart-clip)">
                        {/* X-axis labels */}
                        {visibleIndices.map(i => {
                          const x = xForIndex(i);
                          const showLabel = zoom < 2 || i % Math.ceil(1 / zoom) === 0;
                          return showLabel ? (
                            <text key={months[i]} x={x} y={chartHeight - 8} textAnchor="middle" fill="#71717a" fontSize="11">
                              {months[i]}
                            </text>
                          ) : null;
                        })}

                        {/* Income line */}
                        {incomePath && (
                          <>
                            <path d={incomePath} fill="none" stroke="#22c55e" strokeWidth={2} />
                            {visibleIndices.map(i => (
                              <circle key={`income-${i}`} cx={xForIndex(i)} cy={yForVal(chartData[i].income)} r={zoom > 2 ? 4 : 3} fill="#22c55e" />
                            ))}
                          </>
                        )}

                        {/* Expense line */}
                        {expensePath && (
                          <>
                            <path d={expensePath} fill="none" stroke="#ef4444" strokeWidth={2} />
                            {visibleIndices.map(i => (
                              <circle key={`expense-${i}`} cx={xForIndex(i)} cy={yForVal(chartData[i].expense)} r={zoom > 2 ? 4 : 3} fill="#ef4444" />
                            ))}
                          </>
                        )}

                        {/* Hover zone */}
                        {visibleIndices.map(i => (
                          <rect
                            key={`zone-${i}`}
                            x={xForIndex(i) - xStep / 2}
                            y={chartPadding.top}
                            width={xStep}
                            height={innerH}
                            fill="transparent"
                            onMouseEnter={() => setHoverIdx(i)}
                          />
                        ))}

                        {/* Hover crosshair & tooltip */}
                        {hoverIdx !== null && hoverIdx < chartData.length && (
                          <>
                            <line
                              x1={xForIndex(hoverIdx)}
                              y1={chartPadding.top}
                              x2={xForIndex(hoverIdx)}
                              y2={chartPadding.top + innerH}
                              stroke="#52525b"
                              strokeWidth={1}
                              strokeDasharray="3 3"
                            />
                            <rect
                              x={Math.min(Math.max(xForIndex(hoverIdx) + 10, chartPadding.left), chartWidth - 160)}
                              y={chartPadding.top}
                              width={140}
                              height={72}
                              rx={6}
                              fill="#1a1a24"
                              stroke="#1f1f2e"
                            />
                            <text x={Math.min(Math.max(xForIndex(hoverIdx) + 14, chartPadding.left + 4), chartWidth - 156)} y={chartPadding.top + 18} fill="#71717a" fontSize="11">
                              {months[hoverIdx]}
                            </text>
                            <text x={Math.min(Math.max(xForIndex(hoverIdx) + 14, chartPadding.left + 4), chartWidth - 156)} y={chartPadding.top + 36} fill="#22c55e" fontSize="12">
                              ▲ {chartData[hoverIdx].income.toFixed(2)}
                            </text>
                            <text x={Math.min(Math.max(xForIndex(hoverIdx) + 14, chartPadding.left + 4), chartWidth - 156)} y={chartPadding.top + 52} fill="#ef4444" fontSize="12">
                              ▼ {chartData[hoverIdx].expense.toFixed(2)}
                            </text>
                            <text x={Math.min(Math.max(xForIndex(hoverIdx) + 14, chartPadding.left + 4), chartWidth - 156)} y={chartPadding.top + 68} fill="#a1a1aa" fontSize="11">
                              Net: {(chartData[hoverIdx].income - chartData[hoverIdx].expense).toFixed(2)}
                            </text>
                          </>
                        )}
                      </g>

                      {/* Legend */}
                      <circle cx={chartPadding.left} cy={chartHeight - 2} r={4} fill="#22c55e" />
                      <text x={chartPadding.left + 10} y={chartHeight + 2} fill="#a1a1aa" fontSize="11">Income</text>
                      <circle cx={chartPadding.left + 80} cy={chartHeight - 2} r={4} fill="#ef4444" />
                      <text x={chartPadding.left + 90} y={chartHeight + 2} fill="#a1a1aa" fontSize="11">Expense</text>
                    </svg>
                  </div>
                ) : (
                  <div className="text-center text-gray-400 py-8">No data available</div>
                )}
                <p className="text-xs text-gray-500 mt-2 text-center">Scroll to zoom • Drag to pan</p>
              </Card>
            </Grid.Col>
            <Grid.Col span={4}>
              <Card bg="dark.7" p="lg">
                <h3 className="font-semibold mb-4">Expense by Category</h3>
                <div className="space-y-4">
                  {expenseCategories.length > 0 ? (
                    expenseCategories.slice(0, 8).map((item, index) => {
                      const val = Math.abs(parseFloat(item.amount.replace(/[^0-9.-]/g, ''))) || 0;
                      const percentage = totalExpense > 0 ? (val / totalExpense) * 100 : 0;
                      return (
                        <div key={item.categoryID}>
                          <div className="flex justify-between text-sm mb-1">
                            <span className="truncate max-w-[120px]">{item.categoryName}</span>
                            <span className="text-gray-400">{item.amount}</span>
                          </div>
                          <div className="h-3 bg-dark-6 rounded-full overflow-hidden">
                            <div 
                              className="h-full rounded-full transition-all"
                              style={{ width: `${percentage}%`, backgroundColor: COLORS[index % COLORS.length] }}
                            />
                          </div>
                        </div>
                      );
                    })
                  ) : (
                    <div className="text-center text-gray-400 py-8">
                      No data available
                    </div>
                  )}
                </div>
              </Card>
            </Grid.Col>
          </Grid>
        </Tabs.Panel>

        <Tabs.Panel value="income-expense">
          <Card bg="dark.7" p="lg">
            <h3 className="font-semibold mb-4">Monthly Income & Expense</h3>
            <div className="overflow-x-auto">
              <table className="w-full">
                <thead>
                  <tr className="border-b border-dark-6">
                    <th className="text-left py-2 px-4 text-gray-400">Month</th>
                    <th className="text-right py-2 px-4 text-green-400">Income</th>
                    <th className="text-right py-2 px-4 text-red-400">Expense</th>
                    <th className="text-right py-2 px-4 text-gray-400">Balance</th>
                  </tr>
                </thead>
                <tbody>
                  {sortedMonthlyData.length > 0 ? (
                    sortedMonthlyData.map((item) => {
                      const incomeVal = parseFloat(item.income.replace(/[^0-9.-]/g, '')) || 0;
                      const expenseVal = parseFloat(item.expense.replace(/[^0-9.-]/g, '')) || 0;
                      const balance = incomeVal + expenseVal;
                      return (
                        <tr key={item.month} className="border-b border-dark-7">
                          <td className="py-3 px-4">{item.month}</td>
                          <td className="text-right py-3 px-4 text-green-400">{item.income}</td>
                          <td className="text-right py-3 px-4 text-red-400">{item.expense}</td>
                          <td className={`text-right py-3 px-4 ${balance >= 0 ? 'text-green-400' : 'text-red-400'}`}>
                            {balance >= 0 ? '+' : ''}{item.net}
                          </td>
                        </tr>
                      );
                    })
                  ) : (
                    <tr>
                      <td colSpan={4} className="text-center text-gray-400 py-8">
                        No data available
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </Card>
        </Tabs.Panel>

        <Tabs.Panel value="categories">
          <Card bg="dark.7" p="lg">
            <h3 className="font-semibold mb-4">Category Distribution</h3>
            <div className="grid grid-cols-2 gap-4">
              {categoryData.length > 0 ? (
                categoryData.slice(0, 10).map((item, index) => (
                  <div 
                    key={item.categoryID} 
                    className="bg-dark-8 rounded-lg p-4 flex items-center gap-3"
                  >
                    <div 
                      className="w-4 h-4 rounded-full" 
                      style={{ backgroundColor: COLORS[index % COLORS.length] }}
                    />
                    <div className="flex-1 min-w-0">
                      <div className="font-medium truncate">{item.categoryName}</div>
                      <div className="text-sm text-gray-400">{item.amount}</div>
                    </div>
                    <div className="text-sm px-2 py-1 rounded-full"
                      style={{ backgroundColor: item.isIncome ? 'rgba(34, 197, 94, 0.2)' : 'rgba(239, 68, 68, 0.2)', color: item.isIncome ? '#22c55e' : '#ef4444' }}>
                      {item.isIncome ? 'Income' : 'Expense'}
                    </div>
                  </div>
                ))
              ) : (
                <div className="col-span-2 text-center text-gray-400 py-8">
                  No data available
                </div>
              )}
            </div>
          </Card>
        </Tabs.Panel>

        <Tabs.Panel value="budget">
          <Card bg="dark.7" p="lg">
            <h3 className="font-semibold mb-4">Budget vs Actual</h3>
            <div className="space-y-4">
              {budgetData.length > 0 ? (
                budgetData.slice(0, 10).map((item) => {
                  const budgetVal = parseFloat(item.budget) || 0;
                  const actualCat = categoryData.find(c => c.categoryID === item.categoryID);
                  const actualVal = actualCat ? Math.abs(parseFloat(actualCat.amount.replace(/[^0-9.-]/g, ''))) || 0 : 0;
                  const budgetPercentage = budgetVal > 0 ? (actualVal / budgetVal) * 100 : 0;
                  const isOverBudget = budgetPercentage > 100;
                  return (
                    <div key={`${item.categoryID}-${item.month}`}>
                      <div className="flex justify-between text-sm mb-2">
                        <span>{item.categoryName}</span>
                        <span className="text-gray-400">{actualVal.toFixed(2)} / {budgetVal.toFixed(2)}</span>
                      </div>
                      <div className="h-4 bg-dark-6 rounded-full overflow-hidden flex">
                        <div 
                          className={`h-full rounded-l-full ${isOverBudget ? 'bg-red-500' : 'bg-indigo-500'}`}
                          style={{ width: `${Math.min(budgetPercentage, 100)}%` }}
                        />
                        <div 
                          className="h-full bg-green-500/30"
                          style={{ width: `${100 - Math.min(budgetPercentage, 100)}%` }}
                        />
                      </div>
                    </div>
                  );
                })
              ) : (
                <div className="text-center text-gray-400 py-8">
                  No budget data available
                </div>
              )}
            </div>
          </Card>
        </Tabs.Panel>
      </Tabs>
    </div>
  );
}

export default Reports;
