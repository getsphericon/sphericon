<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Search the available sender resources on this account.
*/
class ConnectionOptionsInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectionOptionsInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectionOptionsInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectionOptionsInput {
        return new ConnectionOptionsInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the dependencies property value. The upstream settings that determine the available resources.
     * @return IntegrationOptionDependencies|null
    */
    public function getDependencies(): ?IntegrationOptionDependencies {
        $val = $this->getBackingStore()->get('dependencies');
        if (is_null($val) || $val instanceof IntegrationOptionDependencies) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'dependencies'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'dependencies' => fn(ParseNode $n) => $o->setDependencies($n->getObjectValue([IntegrationOptionDependencies::class, 'createFromDiscriminatorValue'])),
            'pageToken' => fn(ParseNode $n) => $o->setPageToken($n->getStringValue()),
            'search' => fn(ParseNode $n) => $o->setSearch($n->getStringValue()),
        ];
    }

    /**
     * Gets the pageToken property value. The pageToken property
     * @return string|null
    */
    public function getPageToken(): ?string {
        $val = $this->getBackingStore()->get('pageToken');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'pageToken'");
    }

    /**
     * Gets the search property value. The search property
     * @return string|null
    */
    public function getSearch(): ?string {
        $val = $this->getBackingStore()->get('search');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'search'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('dependencies', $this->getDependencies());
        $writer->writeStringValue('pageToken', $this->getPageToken());
        $writer->writeStringValue('search', $this->getSearch());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the dependencies property value. The upstream settings that determine the available resources.
     * @param IntegrationOptionDependencies|null $value Value to set for the dependencies property.
    */
    public function setDependencies(?IntegrationOptionDependencies $value): void {
        $this->getBackingStore()->set('dependencies', $value);
    }

    /**
     * Sets the pageToken property value. The pageToken property
     * @param string|null $value Value to set for the pageToken property.
    */
    public function setPageToken(?string $value): void {
        $this->getBackingStore()->set('pageToken', $value);
    }

    /**
     * Sets the search property value. The search property
     * @param string|null $value Value to set for the search property.
    */
    public function setSearch(?string $value): void {
        $this->getBackingStore()->set('search', $value);
    }

}
