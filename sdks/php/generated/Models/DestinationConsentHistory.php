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
 * The Consent history of one Destination of the Contact's on a Channel, current or past
*/
class DestinationConsentHistory implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new DestinationConsentHistory and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return DestinationConsentHistory
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): DestinationConsentHistory {
        return new DestinationConsentHistory();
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
     * Gets the current property value. Whether the Contact holds the Destination now: false for an address an Update replaced or a key a Merge dropped
     * @return bool|null
    */
    public function getCurrent(): ?bool {
        $val = $this->getBackingStore()->get('current');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'current'");
    }

    /**
     * Gets the destination property value. The Destination: an email address, a number in E.164, a Telegram user id; null on `telegram` for facts of a Telegram user the Contact has no chat with and no row names
     * @return DestinationConsentHistory_destination|null
    */
    public function getDestination(): ?DestinationConsentHistory_destination {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || $val instanceof DestinationConsentHistory_destination) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * Gets the entries property value. The Destination's facts in the order they occurred
     * @return array<ConsentHistoryEntry>|null
    */
    public function getEntries(): ?array {
        $val = $this->getBackingStore()->get('entries');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ConsentHistoryEntry::class);
            /** @var array<ConsentHistoryEntry>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'entries'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'current' => fn(ParseNode $n) => $o->setCurrent($n->getBooleanValue()),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getObjectValue([DestinationConsentHistory_destination::class, 'createFromDiscriminatorValue'])),
            'entries' => fn(ParseNode $n) => $o->setEntries($n->getCollectionOfObjectValues([ConsentHistoryEntry::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeBooleanValue('current', $this->getCurrent());
        $writer->writeObjectValue('destination', $this->getDestination());
        $writer->writeCollectionOfObjectValues('entries', $this->getEntries());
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
     * Sets the current property value. Whether the Contact holds the Destination now: false for an address an Update replaced or a key a Merge dropped
     * @param bool|null $value Value to set for the current property.
    */
    public function setCurrent(?bool $value): void {
        $this->getBackingStore()->set('current', $value);
    }

    /**
     * Sets the destination property value. The Destination: an email address, a number in E.164, a Telegram user id; null on `telegram` for facts of a Telegram user the Contact has no chat with and no row names
     * @param DestinationConsentHistory_destination|null $value Value to set for the destination property.
    */
    public function setDestination(?DestinationConsentHistory_destination $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the entries property value. The Destination's facts in the order they occurred
     * @param array<ConsentHistoryEntry>|null $value Value to set for the entries property.
    */
    public function setEntries(?array $value): void {
        $this->getBackingStore()->set('entries', $value);
    }

}
