import { courseQuery, courseView } from './course-list'

test('ignores the values of an address that make no sense', () => {
  expect(courseView.parse({ search: 12, status: 'unknown', sort: 'color', page: -1 })).toEqual({
    search: '12',
  })
})

test('turns the address into the query of the API', () => {
  expect(courseQuery({})).toEqual({
    orderBy: 'created_at',
    orderDirection: 'desc',
    page: 1,
    pageSize: 10,
  })
  expect(courseQuery({ search: 'go', status: 'partial', sort: 'title', page: 3 })).toEqual({
    search: 'go',
    status: 'partial',
    orderBy: 'title',
    orderDirection: 'asc',
    page: 3,
    pageSize: 10,
  })
})
