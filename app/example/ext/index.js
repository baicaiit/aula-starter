import workOrderDetails from './work-order-details.js'

export default function (runtime) {
  return {
    drawers: { 'example.work_order.show': { title: 'Work order details', size: 'md', component: workOrderDetails(runtime) } },
  }
}
