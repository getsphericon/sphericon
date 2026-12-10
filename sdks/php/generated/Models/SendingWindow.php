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

/**
 * One of the Workspace's Sending windows (ADR 0134): the hours of each day of the week, in therecipient's local time, in which a marketing message on the Channel may go out; a day it does notlist stays closed. A window with a country is for the numbers of that country and outranks theChannel's own. It opens at least once a week.
*/
class SendingWindow implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SendingWindow and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SendingWindow
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SendingWindow {
        return new SendingWindow();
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
     * Gets the channel property value. The Channel it holds
     * @return SendingWindowChannel|null
    */
    public function getChannel(): ?SendingWindowChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof SendingWindowChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the country property value. The country of the numbers it is for; null for every number on the Channel
     * @return CountryCode|null
    */
    public function getCountry(): ?CountryCode {
        $val = $this->getBackingStore()->get('country');
        if (is_null($val) || $val instanceof CountryCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'country'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(SendingWindowChannel::class)),
            'country' => fn(ParseNode $n) => $o->setCountry($n->getObjectValue([CountryCode::class, 'createFromDiscriminatorValue'])),
            'hours' => fn(ParseNode $n) => $o->setHours($n->getCollectionOfObjectValues([SendingWindowHours::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the hours property value. The hours it is open, at most one entry per day
     * @return array<SendingWindowHours>|null
    */
    public function getHours(): ?array {
        $val = $this->getBackingStore()->get('hours');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SendingWindowHours::class);
            /** @var array<SendingWindowHours>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'hours'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeObjectValue('country', $this->getCountry());
        $writer->writeCollectionOfObjectValues('hours', $this->getHours());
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
     * Sets the channel property value. The Channel it holds
     * @param SendingWindowChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?SendingWindowChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the country property value. The country of the numbers it is for; null for every number on the Channel
     * @param CountryCode|null $value Value to set for the country property.
    */
    public function setCountry(?CountryCode $value): void {
        $this->getBackingStore()->set('country', $value);
    }

    /**
     * Sets the hours property value. The hours it is open, at most one entry per day
     * @param array<SendingWindowHours>|null $value Value to set for the hours property.
    */
    public function setHours(?array $value): void {
        $this->getBackingStore()->set('hours', $value);
    }

}
