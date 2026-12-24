<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

class AnalyticsTelegramRow implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AnalyticsTelegramRow and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AnalyticsTelegramRow
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AnalyticsTelegramRow {
        return new AnalyticsTelegramRow();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The channel property
     * @return AnalyticsTelegramRow_channel|null
    */
    public function getChannel(): ?AnalyticsTelegramRow_channel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof AnalyticsTelegramRow_channel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the current property value. Telegram over some Report days. Telegram reports no delivery and no opens.
     * @return AnalyticsTelegramFigures|null
    */
    public function getCurrent(): ?AnalyticsTelegramFigures {
        $val = $this->getBackingStore()->get('current');
        if (is_null($val) || $val instanceof AnalyticsTelegramFigures) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'current'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(AnalyticsTelegramRow_channel::class)),
            'current' => fn(ParseNode $n) => $o->setCurrent($n->getObjectValue([AnalyticsTelegramFigures::class, 'createFromDiscriminatorValue'])),
            'previous' => fn(ParseNode $n) => $o->setPrevious($n->getObjectValue([AnalyticsTelegramFigures::class, 'createFromDiscriminatorValue'])),
            'previousRevenuePerRecipient' => fn(ParseNode $n) => $o->setPreviousRevenuePerRecipient($n->getObjectValue([RevenuePerRecipient::class, 'createFromDiscriminatorValue'])),
            'reachable' => fn(ParseNode $n) => $o->setReachable($n->getIntegerValue()),
            'revenuePerRecipient' => fn(ParseNode $n) => $o->setRevenuePerRecipient($n->getObjectValue([RevenuePerRecipient::class, 'createFromDiscriminatorValue'])),
            'series' => fn(ParseNode $n) => $o->setSeries($n->getCollectionOfObjectValues([AnalyticsTelegramFigures::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the previous property value. Telegram over some Report days. Telegram reports no delivery and no opens.
     * @return AnalyticsTelegramFigures|null
    */
    public function getPrevious(): ?AnalyticsTelegramFigures {
        $val = $this->getBackingStore()->get('previous');
        if (is_null($val) || $val instanceof AnalyticsTelegramFigures) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previous'");
    }

    /**
     * Gets the previousRevenuePerRecipient property value. The same of the messages sent in the period before
     * @return RevenuePerRecipient|null
    */
    public function getPreviousRevenuePerRecipient(): ?RevenuePerRecipient {
        $val = $this->getBackingStore()->get('previousRevenuePerRecipient');
        if (is_null($val) || $val instanceof RevenuePerRecipient) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'previousRevenuePerRecipient'");
    }

    /**
     * Gets the reachable property value. Contacts a marketing Broadcast on the Channel would reach now
     * @return int|null
    */
    public function getReachable(): ?int {
        $val = $this->getBackingStore()->get('reachable');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reachable'");
    }

    /**
     * Gets the revenuePerRecipient property value. What the messages sent in the period earned, whenever the Orders were paid. It is not a part of `attributedRevenue`, which is by the day of the Order.
     * @return RevenuePerRecipient|null
    */
    public function getRevenuePerRecipient(): ?RevenuePerRecipient {
        $val = $this->getBackingStore()->get('revenuePerRecipient');
        if (is_null($val) || $val instanceof RevenuePerRecipient) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revenuePerRecipient'");
    }

    /**
     * Gets the series property value. The period by `interval`, oldest first; absent without `interval`
     * @return array<AnalyticsTelegramFigures>|null
    */
    public function getSeries(): ?array {
        $val = $this->getBackingStore()->get('series');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AnalyticsTelegramFigures::class);
            /** @var array<AnalyticsTelegramFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'series'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeObjectValue('current', $this->getCurrent());
        $writer->writeObjectValue('previous', $this->getPrevious());
        $writer->writeObjectValue('previousRevenuePerRecipient', $this->getPreviousRevenuePerRecipient());
        $writer->writeIntegerValue('reachable', $this->getReachable());
        $writer->writeObjectValue('revenuePerRecipient', $this->getRevenuePerRecipient());
        $writer->writeCollectionOfObjectValues('series', $this->getSeries());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The channel property
     * @param AnalyticsTelegramRow_channel|null $value Value to set for the channel property.
    */
    public function setChannel(?AnalyticsTelegramRow_channel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the current property value. Telegram over some Report days. Telegram reports no delivery and no opens.
     * @param AnalyticsTelegramFigures|null $value Value to set for the current property.
    */
    public function setCurrent(?AnalyticsTelegramFigures $value): void {
        $this->getBackingStore()->set('current', $value);
    }

    /**
     * Sets the previous property value. Telegram over some Report days. Telegram reports no delivery and no opens.
     * @param AnalyticsTelegramFigures|null $value Value to set for the previous property.
    */
    public function setPrevious(?AnalyticsTelegramFigures $value): void {
        $this->getBackingStore()->set('previous', $value);
    }

    /**
     * Sets the previousRevenuePerRecipient property value. The same of the messages sent in the period before
     * @param RevenuePerRecipient|null $value Value to set for the previousRevenuePerRecipient property.
    */
    public function setPreviousRevenuePerRecipient(?RevenuePerRecipient $value): void {
        $this->getBackingStore()->set('previousRevenuePerRecipient', $value);
    }

    /**
     * Sets the reachable property value. Contacts a marketing Broadcast on the Channel would reach now
     * @param int|null $value Value to set for the reachable property.
    */
    public function setReachable(?int $value): void {
        $this->getBackingStore()->set('reachable', $value);
    }

    /**
     * Sets the revenuePerRecipient property value. What the messages sent in the period earned, whenever the Orders were paid. It is not a part of `attributedRevenue`, which is by the day of the Order.
     * @param RevenuePerRecipient|null $value Value to set for the revenuePerRecipient property.
    */
    public function setRevenuePerRecipient(?RevenuePerRecipient $value): void {
        $this->getBackingStore()->set('revenuePerRecipient', $value);
    }

    /**
     * Sets the series property value. The period by `interval`, oldest first; absent without `interval`
     * @param array<AnalyticsTelegramFigures>|null $value Value to set for the series property.
    */
    public function setSeries(?array $value): void {
        $this->getBackingStore()->set('series', $value);
    }

}
