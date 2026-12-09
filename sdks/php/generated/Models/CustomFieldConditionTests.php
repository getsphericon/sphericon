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
 * The tests a Condition's Custom field test takes on a field of one type, each with theoperators it takes there; an empty list is a test the type does not take
*/
class CustomFieldConditionTests implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CustomFieldConditionTests and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CustomFieldConditionTests
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CustomFieldConditionTests {
        return new CustomFieldConditionTests();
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'moment' => fn(ParseNode $n) => $o->setMoment($n->getCollectionOfEnumValues(MomentOperator::class)),
            'number' => fn(ParseNode $n) => $o->setNumber($n->getCollectionOfEnumValues(NumberOperator::class)),
            'presence' => fn(ParseNode $n) => $o->setPresence($n->getCollectionOfEnumValues(PresenceOperator::class)),
            'text' => fn(ParseNode $n) => $o->setText($n->getCollectionOfEnumValues(TextOperator::class)),
            'withinLast' => fn(ParseNode $n) => $o->setWithinLast($n->getBooleanValue()),
        ];
    }

    /**
     * Gets the moment property value. The operators of a moment test
     * @return array<MomentOperator>|null
    */
    public function getMoment(): ?array {
        $val = $this->getBackingStore()->get('moment');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, MomentOperator::class);
            /** @var array<MomentOperator>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'moment'");
    }

    /**
     * Gets the number property value. The operators of a number test
     * @return array<NumberOperator>|null
    */
    public function getNumber(): ?array {
        $val = $this->getBackingStore()->get('number');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, NumberOperator::class);
            /** @var array<NumberOperator>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'number'");
    }

    /**
     * Gets the presence property value. The operators of a presence test
     * @return array<PresenceOperator>|null
    */
    public function getPresence(): ?array {
        $val = $this->getBackingStore()->get('presence');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, PresenceOperator::class);
            /** @var array<PresenceOperator>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'presence'");
    }

    /**
     * Gets the text property value. The operators of a text test
     * @return array<TextOperator>|null
    */
    public function getText(): ?array {
        $val = $this->getBackingStore()->get('text');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, TextOperator::class);
            /** @var array<TextOperator>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'text'");
    }

    /**
     * Gets the withinLast property value. Whether it takes the test of the last days
     * @return bool|null
    */
    public function getWithinLast(): ?bool {
        $val = $this->getBackingStore()->get('withinLast');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'withinLast'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfEnumValues('moment', $this->getMoment());
        $writer->writeCollectionOfEnumValues('number', $this->getNumber());
        $writer->writeCollectionOfEnumValues('presence', $this->getPresence());
        $writer->writeCollectionOfEnumValues('text', $this->getText());
        $writer->writeBooleanValue('withinLast', $this->getWithinLast());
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
     * Sets the moment property value. The operators of a moment test
     * @param array<MomentOperator>|null $value Value to set for the moment property.
    */
    public function setMoment(?array $value): void {
        $this->getBackingStore()->set('moment', $value);
    }

    /**
     * Sets the number property value. The operators of a number test
     * @param array<NumberOperator>|null $value Value to set for the number property.
    */
    public function setNumber(?array $value): void {
        $this->getBackingStore()->set('number', $value);
    }

    /**
     * Sets the presence property value. The operators of a presence test
     * @param array<PresenceOperator>|null $value Value to set for the presence property.
    */
    public function setPresence(?array $value): void {
        $this->getBackingStore()->set('presence', $value);
    }

    /**
     * Sets the text property value. The operators of a text test
     * @param array<TextOperator>|null $value Value to set for the text property.
    */
    public function setText(?array $value): void {
        $this->getBackingStore()->set('text', $value);
    }

    /**
     * Sets the withinLast property value. Whether it takes the test of the last days
     * @param bool|null $value Value to set for the withinLast property.
    */
    public function setWithinLast(?bool $value): void {
        $this->getBackingStore()->set('withinLast', $value);
    }

}
