package main

import (
	"context"
	"fmt"
	"log"

	"github.com/ian-park-ctx/kamis-client/kamis"
)

func main() {
	c, err := kamis.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	out, err := c.DailyPriceByCategoryList(context.Background(), kamis.DailyPriceByCategoryListRequest{
		ProductClsCode:    "02",
		ItemCategoryCode:  "200",
		CountryCode:       "1101",
		Regday:            "2015-10-01",
		ConvertKgYN:       "N",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Item=%s Kind=%s Day1=%s Dpr1=%s\n", out.ItemName, out.KindName, out.Day1, out.Dpr1)
}

